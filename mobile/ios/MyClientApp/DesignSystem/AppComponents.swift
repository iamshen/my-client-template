import SwiftUI

struct AppHeading: View {
    let title: String
    var body: some View {
        Text(title).font(.title2.weight(.medium))
            .foregroundStyle(AppPalette.text)
            .accessibilityAddTraits(.isHeader)
    }
}
