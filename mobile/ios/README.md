# iOS · SwiftUI

Create an iOS 18+ SwiftUI project in Xcode with application module MyClientApp and bundle ID com.example.myclient. Remove the generated entry point and view, add MyClientApp/ to the app target and MyClientTests/ to its XCTest target. Set the display name to MyClient. Run Product → Test and preview both appearances and languages.

For Live Activities add a Widget Extension with Live Activity enabled. Include Shared/AppLiveActivityAttributes.swift in both targets, set NSSupportsLiveActivities to YES in the app, and use ActivityConfiguration(for: AppLiveActivityAttributes.self) in the extension. Present title and progress on the Lock Screen and expanded Dynamic Island, a short percentage in compact/minimal regions. Check ActivityAuthorizationInfo().areActivitiesEnabled before requesting an activity. Update from committed revisions and end it at completion. No entitlement, signing identity, widget target or push service is provisioned here.
