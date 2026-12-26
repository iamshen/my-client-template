# Android · Compose

Use JDK 21, Android SDK 35 and Gradle 8.10.2. Set ANDROID_HOME or an untracked local.properties. From this directory run `gradle :app:testDebugUnitTest :app:assembleDebug` then `gradle :app:installDebug` with a connected device. The first build needs the declared dependencies cached or access to Google's and Maven Central repositories. No wrapper binary or signing secrets are included. Verify light/dark, Chinese/English and large text. The density switch is local to this starter.
