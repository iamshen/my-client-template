import SwiftUI

struct RootView: View {
    @Environment(AppStore.self) private var store
    @Environment(\.locale) private var locale

    var body: some View {
        @Bindable var state = store
        let copy = AppL10n(locale: locale)
        VStack(alignment: .leading, spacing: store.compact ? 8 : 16) {
            AppHeading(title: copy.workspace)
            Toggle(copy.compact, isOn: $state.compact)
                .tint(AppPalette.accent)
            Spacer()
        }
        .padding(20)
        .foregroundStyle(AppPalette.text)
        .background(AppPalette.background)
    }
}
