# Air VPN

A build of [Clash Meta for Android](https://github.com/MetaCubeX/ClashMetaForAndroid) (v2.11.38) for a TV box that nobody should have to configure. Same app and same subscriptions; three things changed:

1. **Connects by itself.** Opening the app starts the VPN. It also starts when the TV starts.
2. **Picks the server by itself.** Every profile gets an extra group, **Air Auto**, holding the Singapore, Japan and USA servers of the subscription. It measures them, uses the fastest one that answers, tests again every 3 minutes, and moves to another server when the current one stops answering. Air Auto is placed first in each manual group that lists servers, so it is the default without touching anything. If a profile has no Singapore, Japan or USA server, Air Auto holds all servers.
3. **Says what it chose.** The main screen shows "Connected through: <server>" after connecting.

It installs next to the original app (`app.airvpn`), so the original can stay until this one is proven.

## Set up (once)

1. Install the APK from [Releases](../../releases) and open **Air VPN**.
2. **Profiles → + → URL**: paste the subscription link, save, and select the profile.
3. Go back. The first time, Android asks to allow the VPN: choose OK.

From then on: open the app (or just turn the TV on) and it is connected. A server chosen by hand in **Proxy** overrides Air Auto for that group; choose **Air Auto** there to go back.

## Where the changes are

- `core/src/main/golang/native/config/airauto.go` and one line in `process.go`: the Air Auto group.
- `app/src/main/java/com/github/kr328/clash/MainActivity.kt`: connect on open, show the chosen server.
- `app/src/main/java/com/github/kr328/clash/RestartReceiver.kt`: always connect on boot.
- `build.gradle.kts`, `core/build.gradle.kts`, `design/src/main/res/values/strings.xml`: name, application id, ARM-only build, signing key path.

## Build

JDK 21, Android SDK 35, NDK 29.0.14206865, CMake 3.22.1, Go 1.26.

```
git submodule update --init --recursive
./gradlew app:assembleMetaRelease
```

Licence: GPL-3.0, as upstream. The upstream README follows.

---

## Clash Meta for Android

A Graphical user interface of [Clash.Meta](https://github.com/MetaCubeX/Clash.Meta) for Android

### Feature

Feature of [Clash.Meta](https://github.com/MetaCubeX/Clash.Meta)

[<img src="https://fdroid.gitlab.io/artwork/badge/get-it-on.png"
     alt="Get it on F-Droid"
     height="80">](https://f-droid.org/packages/com.github.metacubex.clash.meta/)

### Requirement

- Android 5.0+ (minimum)
- Android 7.0+ (recommend)
- `armeabi-v7a` , `arm64-v8a`, `x86` or `x86_64` Architecture

### Build

1. Update submodules

   ```bash
   git submodule update --init --recursive
   ```

2. Install **OpenJDK 11**, **Android SDK**, **CMake** and **Golang**

3. Create `local.properties` in project root with

   ```properties
   sdk.dir=/path/to/android-sdk
   ```

4. (Optional) Custom app package name. Add the following configuration to `local.properties`.

   ```properties
   # config your ownn applicationId, or it will be 'com.github.metacubex.clash'
   custom.application.id=com.my.compile.clash
   # remove application id suffix, or the applicaion id will be 'com.github.metacubex.clash.alpha'
   remove.suffix=true

5. Create `signing.properties` in project root with

   ```properties
   keystore.path=/path/to/keystore/file
   keystore.password=<key store password>
   key.alias=<key alias>
   key.password=<key password>
   ```

6. Build

   ```bash
   ./gradlew app:assembleAlphaRelease
   ```

### Automation

APP package name is `com.github.metacubex.clash.meta`

- Toggle Clash.Meta service status
  - Send intent to activity `com.github.kr328.clash.ExternalControlActivity` with action `com.github.metacubex.clash.meta.action.TOGGLE_CLASH`
- Start Clash.Meta service
  - Send intent to activity `com.github.kr328.clash.ExternalControlActivity` with action `com.github.metacubex.clash.meta.action.START_CLASH`
- Stop Clash.Meta service
  - Send intent to activity `com.github.kr328.clash.ExternalControlActivity` with action `com.github.metacubex.clash.meta.action.STOP_CLASH`
- Import a profile
  - URL Scheme `clash://install-config?url=<encoded URI>` or `clashmeta://install-config?url=<encoded URI>`

### Contribution and Project Maintenance

#### Meta Kernel

- CMFA uses the kernel from `android-real` branch under `MetaCubeX/Clash.Meta`, which is a merge of the main `Alpha` branch and `android-open`.
  - If you want to contribute to the kernel, make PRs to `Alpha` branch of the Meta kernel repository.
  - If you want to contribute Android-specific patches to the kernel, make PRs to  `android-open` branch of the Meta kernel repository.

#### Maintenance

- When `MetaCubeX/Clash.Meta` kernel is updated to a new version, the `Update Dependencies` actions in this repo will be triggered automatically.
  - It will pull the new version of the meta kernel, update all the golang dependencies, and create a PR without manual intervention.
  - If there is any compile error in PR, you need to fix it before merging. Alternatively, you may merge the PR directly.
- Manually triggering `Build Pre-Release` actions will compile and publish a `PreRelease` version.
- Manually triggering `Build Release` actions will compile, tag and publish a `Release` version.
  - You must fill the blank `Release Tag` with the tag you want to release in the format of `v1.2.3`.
  - `versionName` and `versionCode` in `build.gradle.kts` will be automatically bumped to the tag you filled above.
