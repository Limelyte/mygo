package dev.mygo

import android.Manifest
import android.app.AlarmManager
import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.ActivityNotFoundException
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.net.Uri
import android.os.Build
import android.provider.Settings
import org.json.JSONArray
import org.json.JSONObject

class SchedulePlugin : MyGoPlugin {
    override fun call(method: String, args: JSONObject, reply: PluginReply) {
        val c = PluginHost.context
        when (method) {
            "allow" -> {
                val allowed = { (c.getSystemService(Context.NOTIFICATION_SERVICE) as NotificationManager).areNotificationsEnabled() }
                if (Build.VERSION.SDK_INT < 33) {
                    reply.success(JSONObject().put("granted", allowed()))
                } else {
                    PluginHost.requestPermissions(arrayOf(Manifest.permission.POST_NOTIFICATIONS)) {
                        reply.success(JSONObject().put("granted", it && allowed()))
                    }
                }
            }
            "exact" -> reply.success(JSONObject().put("exact", Schedule.exact(c)))
            "askExact" -> {
                if (Build.VERSION.SDK_INT >= 31) {
                    val page = Intent(Settings.ACTION_REQUEST_SCHEDULE_EXACT_ALARM, Uri.parse("package:" + c.packageName))
                    try {
                        c.startActivity(page.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK))
                    } catch (e: ActivityNotFoundException) {
                        return reply.failure(PluginFailure("Failed", "the settings have no such page"))
                    }
                }
                reply.success(null)
            }
            "set" -> {
                Schedule.keep(c, args.optString("channel"), args.optJSONArray("items") ?: JSONArray())
                reply.success(null)
            }
            else -> reply.failure(PluginFailure("NoMethod", method))
        }
    }
}

/**
 * What is scheduled, in a file of its own that needs no Go: alarms go with a
 * restart and an update, and the receiver sets them again. Alarms wait for
 * the soonest only.
 */
internal object Schedule {
    private const val FILE = "mygo.schedule"
    private const val CHANNEL = "mygo.schedule"

    fun exact(c: Context) = Build.VERSION.SDK_INT < 31 || (c.getSystemService(Context.ALARM_SERVICE) as AlarmManager).canScheduleExactAlarms()

    private fun prefs(c: Context) = c.getSharedPreferences(FILE, Context.MODE_PRIVATE)

    @Synchronized
    fun keep(c: Context, channel: String, items: JSONArray) {
        prefs(c).edit().putString("channel", channel).putString("items", items.toString()).commit()
        arm(c, items)
    }

    /** Shows those whose time has come and waits for the next. */
    @Synchronized
    fun run(c: Context) {
        val items = runCatching { JSONArray(prefs(c).getString("items", "[]")) }.getOrElse { JSONArray() }
        val now = System.currentTimeMillis()
        val rest = JSONArray()
        for (i in 0 until items.length()) {
            val item = items.getJSONObject(i)
            if (item.getLong("at") <= now) show(c, item) else rest.put(item)
        }
        if (rest.length() != items.length()) prefs(c).edit().putString("items", rest.toString()).commit()
        arm(c, rest)
    }

    private fun arm(c: Context, items: JSONArray) {
        val alarms = c.getSystemService(Context.ALARM_SERVICE) as AlarmManager
        fun wake(code: Int) =
            PendingIntent.getBroadcast(c, code, Intent(c, ScheduleReceiver::class.java), PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT)
        alarms.cancel(wake(0))
        alarms.cancel(wake(1))
        if (items.length() == 0) return
        val at = (0 until items.length()).minOf { items.getJSONObject(it).getLong("at") }
        if (exact(c)) {
            alarms.setExactAndAllowWhileIdle(AlarmManager.RTC_WAKEUP, at, wake(0))
            return
        }
        // The first rings also while the device sleeps, but up to an hour
        // late; the second within 10 minutes, the least there is, once awake.
        alarms.setAndAllowWhileIdle(AlarmManager.RTC_WAKEUP, at, wake(0))
        alarms.setWindow(AlarmManager.RTC_WAKEUP, at, 10 * 60 * 1000L, wake(1))
    }

    private fun show(c: Context, item: JSONObject) {
        val nm = c.getSystemService(Context.NOTIFICATION_SERVICE) as NotificationManager
        // Made again, a channel only takes its new name.
        nm.createNotificationChannel(NotificationChannel(CHANNEL, prefs(c).getString("channel", null) ?: "Reminders", NotificationManager.IMPORTANCE_HIGH))
        val id = item.getString("id")
        val open = Intent(c, MyGoActivity::class.java).putExtra("mygo.notification", id).addFlags(Intent.FLAG_ACTIVITY_SINGLE_TOP)
        val pi = PendingIntent.getActivity(c, id.hashCode(), open, PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT)
        val body = item.optString("body")
        val b = Notification.Builder(c, CHANNEL)
            .setSmallIcon(PluginHost.notificationIcon(c))
            .setContentTitle(item.optString("title"))
            .setContentIntent(pi)
            .setCategory(Notification.CATEGORY_REMINDER)
            .setAutoCancel(true)
        if (body.isNotEmpty()) b.setContentText(body)
        nm.notify(id, 0, b.build())
    }
}

class ScheduleReceiver : BroadcastReceiver() {
    override fun onReceive(c: Context, intent: Intent) = Schedule.run(c)
}
