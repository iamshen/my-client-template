import XCTest
@testable import MyClientApp

final class RowKeysTests: XCTestCase {
    func testAcknowledgementKeepsIdentity() {
        var rows = RowKeys()
        let send = SendKey()
        let pending = rows.resolve(send: send)
        XCTAssertEqual(pending, rows.resolve(send: send, entity: "42"))
        XCTAssertEqual(pending, rows.resolve(entity: "42"))
        XCTAssertNotEqual(pending, rows.resolve(entity: "43"))
    }
}
