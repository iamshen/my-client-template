import Foundation
import Observation

struct SendKey: Hashable, Codable { let value: UUID
    init(_ value: UUID = UUID()) { self.value = value }
}
struct RowKey: Hashable, Codable { let value: UUID }

struct RowKeys {
    private var sends: [SendKey: RowKey] = [:]
    private var entities: [String: RowKey] = [:]

    mutating func resolve(send: SendKey? = nil, entity: String? = nil) -> RowKey {
        precondition(send != nil || entity != nil)
        let key = send.flatMap { sends[$0] } ?? entity.flatMap { entities[$0] }
            ?? RowKey(value: send?.value ?? UUID())
        if let send { sends[send] = key }
        if let entity { entities[entity] = key }
        return key
    }
}

@Observable final class AppStore {
    var compact = false
    var rows = RowKeys()
}
