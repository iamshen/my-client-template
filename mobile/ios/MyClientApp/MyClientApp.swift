import SwiftUI

@main
struct MyClientApp: App {
    @State private var store = AppStore()

    var body: some Scene {
        WindowGroup { RootView().environment(store) }
    }
}
