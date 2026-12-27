package dev.mygo

import android.view.View
import android.view.accessibility.AccessibilityNodeInfo
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class AccessibilityTest {
    private fun node(
        id: Long,
        role: Long = 2L,
        label: String = "",
        x: Double = 0.0,
        y: Double = 0.0,
        w: Double = 100.0,
        h: Double = 40.0,
        states: Long = 1L,
        actions: Long = 3L,
    ) = Node(id, 0L, role, label, "", "", x, y, w, h, states, actions)

    @Test fun hitTestPicksInnermostVisibleNode() {
        val group = node(id = 1, role = 30, label = "Controls", x = 0.0, y = 0.0, w = 300.0, h = 100.0)
        val first = node(id = 2, role = 2, label = "Play", x = 10.0, y = 10.0, w = 80.0, h = 40.0)
        val second = node(id = 3, role = 2, label = "Stop", x = 110.0, y = 10.0, w = 80.0, h = 40.0)
        val offscreen = node(id = 4, role = 2, label = "Hidden", x = 10.0, y = 10.0, w = 80.0, h = 40.0, states = 1024L)
        val nodes = listOf(group, first, second, offscreen)

        assertEquals(2, Node.hitTest(nodes, 50.0, 25.0))
        assertEquals(3, Node.hitTest(nodes, 150.0, 25.0))
        assertEquals(1, Node.hitTest(nodes, 250.0, 80.0))
        assertEquals(View.NO_ID, Node.hitTest(nodes, 350.0, 25.0))
        assertEquals(View.NO_ID, Node.hitTest(nodes, -1.0, 25.0))
    }

    @Test fun hitTestSkipsEmptyNodes() {
        val empty = node(id = 5, x = 10.0, y = 10.0, w = 0.0, h = 40.0)
        assertEquals(View.NO_ID, Node.hitTest(listOf(empty), 10.0, 20.0))
    }

    @Test fun actionNamesMapAndroidActionsToGo() {
        assertEquals("press", Node.actionName(AccessibilityNodeInfo.ACTION_CLICK))
        assertEquals("focus", Node.actionName(AccessibilityNodeInfo.ACTION_FOCUS))
        assertEquals("increment", Node.actionName(AccessibilityNodeInfo.ACTION_SCROLL_FORWARD))
        assertEquals("decrement", Node.actionName(AccessibilityNodeInfo.ACTION_SCROLL_BACKWARD))
        assertEquals("scrollIntoView", Node.actionName(Node.ACTION_SHOW_ON_SCREEN_ID))
        assertEquals("expand", Node.actionName(AccessibilityNodeInfo.ACTION_EXPAND))
        assertEquals("collapse", Node.actionName(AccessibilityNodeInfo.ACTION_COLLAPSE))
        assertNull(Node.actionName(AccessibilityNodeInfo.ACTION_COPY))
    }

    @Test fun classNamesMatchRoles() {
        assertEquals("android.widget.TextView", node(id = 1, role = 1).className)
        assertEquals("android.widget.Button", node(id = 2, role = 2).className)
        assertEquals("android.widget.Button", node(id = 3, role = 16).className)
        assertEquals("android.widget.Button", node(id = 4, role = 28).className)
        assertEquals("android.widget.Button", node(id = 5, role = 33).className)
        assertEquals("android.widget.CheckBox", node(id = 6, role = 4).className)
        assertEquals("android.widget.CheckBox", node(id = 7, role = 41).className)
        assertEquals("android.widget.RadioButton", node(id = 8, role = 5).className)
        assertEquals("android.widget.RadioButton", node(id = 9, role = 42).className)
        assertEquals("android.widget.EditText", node(id = 10, role = 9).className)
    }

    @Test fun decodeReadsNodesAndSkipsUnnamedGroups() {
        val w = WireWriter()
        // Unnamed group: skipped
        w.int(1); w.int(0); w.int(0); w.string(""); w.string(""); w.string("")
        w.float(0.0); w.float(0.0); w.float(300.0); w.float(200.0); w.int(0); w.int(0); w.int(0); w.int(0)
        // Button: kept
        w.int(4); w.int(1); w.int(2); w.string("Play"); w.string(""); w.string("Starts song")
        w.float(10.0); w.float(20.0); w.float(80.0); w.float(40.0); w.int(1); w.int(3); w.int(0); w.int(0)

        val decoded = Node.decode(w.toByteArray())
        assertEquals(1, decoded.size)
        assertEquals(4L, decoded[0].id)
        assertEquals("Play", decoded[0].label)
        assertEquals("Starts song", decoded[0].hint)
        assertEquals(3L, decoded[0].actions)
    }

    // A web view's node has no name, and stands where the page's elements go.
    @Test fun decodeKeepsHeldViewsInPlace() {
        val w = WireWriter()
        fun put(id: Long, role: Long, label: String, y: Double, view: Long) {
            w.int(id); w.int(0); w.int(role); w.string(label); w.string(""); w.string("")
            w.float(0.0); w.float(y); w.float(100.0); w.float(40.0); w.int(0); w.int(0); w.int(0); w.int(view)
        }
        put(2, 2, "Back", 0.0, 0)
        put((1L shl 62) or 3, 0, "", 40.0, 7)
        put(4, 2, "Bold", 80.0, 0)

        val decoded = Node.decode(w.toByteArray())
        assertEquals(listOf(0L, 7L, 0L), decoded.map { it.view })
        assertEquals(listOf("Back", "", "Bold"), decoded.map { it.label })
        assertEquals(2, Node.hitTest(decoded, 50.0, 20.0))
        assertEquals(View.NO_ID, Node.hitTest(decoded, 50.0, 60.0))
        assertEquals(4, Node.hitTest(decoded, 50.0, 100.0))
    }
}
