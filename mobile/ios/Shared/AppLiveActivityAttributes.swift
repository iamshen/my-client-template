import ActivityKit

public struct AppLiveActivityAttributes: ActivityAttributes {
    public struct ContentState: Codable, Hashable {
        public var title: String
        public var progress: Double
        public var revision: Int
        public init(title: String, progress: Double, revision: Int) {
            self.title = title
            self.progress = min(1, max(0, progress))
            self.revision = revision
        }
    }
    public let entityID: String
    public init(entityID: String) { self.entityID = entityID }
}
