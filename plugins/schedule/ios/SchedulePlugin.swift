import Foundation
import UserNotifications

final class SchedulePlugin: NSObject, MyGoPlugin {
    private let center = UNUserNotificationCenter.current()
    // Its own are told by this in their userInfo from those of others.
    private let mark = "mygo.schedule"
    // One replaces the last whole: a set waits for the one before.
    private var setting = false
    private var waiting: [([String: Any], PluginReply)] = []

    func call(_ method: String, _ args: [String: Any], _ reply: @escaping PluginReply) {
        switch method {
        case "allow":
            center.requestAuthorization(options: [.alert, .sound, .badge]) { granted, _ in
                DispatchQueue.main.async { reply(.success(["granted": granted])) }
            }
        case "exact":
            reply(.success(["exact": true]))
        case "askExact":
            reply(.success(nil))
        case "set":
            waiting.append((args, reply))
            next()
        default:
            reply(.failure(PluginFailure("NoMethod", method)))
        }
    }

    private func next() {
        guard !setting, !waiting.isEmpty else { return }
        setting = true
        let (args, reply) = waiting.removeFirst()
        center.getPendingNotificationRequests { have in
            let ours = have.filter { $0.content.userInfo[self.mark] != nil }.map(\.identifier)
            self.center.removePendingNotificationRequests(withIdentifiers: ours)
            let group = DispatchGroup()
            let lock = NSLock()
            var failure: String?
            for item in args["items"] as? [[String: Any]] ?? [] {
                guard let id = item["id"] as? String, let at = (item["at"] as? NSNumber)?.doubleValue else { continue }
                let content = UNMutableNotificationContent()
                content.title = item["title"] as? String ?? ""
                content.body = item["body"] as? String ?? ""
                content.sound = .default
                content.userInfo = [self.mark: true]
                // The instant itself, wherever the device is by then.
                var calendar = Calendar(identifier: .gregorian)
                calendar.timeZone = TimeZone(secondsFromGMT: 0)!
                var parts = calendar.dateComponents([.year, .month, .day, .hour, .minute, .second], from: Date(timeIntervalSince1970: at / 1000))
                parts.timeZone = calendar.timeZone
                parts.calendar = calendar
                let trigger = UNCalendarNotificationTrigger(dateMatching: parts, repeats: false)
                group.enter()
                self.center.add(UNNotificationRequest(identifier: id, content: content, trigger: trigger)) { error in
                    if let error { lock.lock(); failure = failure ?? error.localizedDescription; lock.unlock() }
                    group.leave()
                }
            }
            group.notify(queue: .main) {
                if let failure { reply(.failure(PluginFailure("Failed", failure))) } else { reply(.success(nil)) }
                self.setting = false
                self.next()
            }
        }
    }
}
