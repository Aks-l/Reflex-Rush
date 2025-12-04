# Reflex Rush - Installation Guide

## Prerequisites

### Backend
| Tool | Version | Download | Guide |
|------|---------|----------|-------|
| Docker Desktop | Latest | [docker.com](https://www.docker.com/products/docker-desktop/) | [Installation](https://docs.docker.com/desktop/) |

### Godot Development
| Tool | Version | Download | Guide |
|------|---------|----------|-------|
| Godot Engine | 4.5+ | [godotengine.org](https://godotengine.org/download) | [Getting Started](https://docs.godotengine.org/en/stable/getting_started/introduction/index.html) |
| Android SDK | Latest | [Android Studio](https://developer.android.com/studio) | [SDK Setup](https://developer.android.com/studio/intro/update#sdk-manager) |
| Java JDK | 17+ | [adoptium.net](https://adoptium.net/) | [Installation](https://adoptium.net/installation/) |

---

## Part 1: Backend Setup

```bash
# Clone and start
git clone https://gitlab.stud.idi.ntnu.no/akselhw/prog2052_h25_grp6.git
cd prog2052_h25_grp6/backend
docker-compose up -d

# Verify
curl http://localhost:8080/health  # Should return {"status":"ok"}

# Stop
docker-compose down
```

API documentation: http://localhost:8080/docs

---

## Part 2: Godot Client Setup

1. **Install Godot 4.5** - Standard version (not .NET)

2. **Import project:** Open Godot → Import → select `app/project.godot`

3. **Configure backend** in `app/autoload/globals.gd`:
   ```gdscript
   const backend_ip = "http://localhost:8080/v1"
   const ws_ip = "ws://localhost:8080/v1/ws/match"
   ```

4. **Test:** Press F5 to run in editor

---

## Part 3: Android Export

> 📖 **Full guide:** [Godot Exporting for Android](https://docs.godotengine.org/en/stable/tutorials/export/exporting_for_android.html)

### Setup

1. **Android SDK** - Install via [Android Studio](https://developer.android.com/studio/install), then Tools > SDK Manager

2. **Java JDK 17+** - Install from [Adoptium](https://adoptium.net/installation/) and set `JAVA_HOME`

3. **Configure Godot:** Editor > Editor Settings > Export > Android → Set SDK and JDK paths

4. **Create keystore:**
   ```bash
   keytool -keyalg RSA -genkeypair -alias androiddebugkey -keypass android -keystore debug.keystore -storepass android -dname "CN=Android Debug,O=Android,C=US" -validity 9999 -deststoretype pkcs12
   ```
   Then set path in Editor Settings > Export > Android ([Keystore guide](https://docs.godotengine.org/en/stable/tutorials/export/exporting_for_android.html#setting-up-the-keystore))

5. **Export templates:** Editor > Manage Export Templates > Download and Install

6. **Export:** Project > Export > Add Android > Export Project

### Install on Device

Enable [Developer Options & USB Debugging](https://developer.android.com/studio/debug/dev-options), then transfer APK to device and install, or use Godot's one-click deploy (Android icon in toolbar).

---

## Part 4: Connecting Client to Backend

| Scenario | `globals.gd` Configuration |
|----------|---------------------------|
| Local (same machine) | `http://localhost:8080/v1` |
| Local network (phone to PC) | `http://192.168.x.x:8080/v1` (PC's IP via `ipconfig`/`ifconfig`) |
| Production | `http://YOUR_SERVER_IP/v1` |

⚠️ **Re-export APK after changing `globals.gd`**

---

## Part 5: OpenStack Deployment

> 📖 **Full guide:** [deploy/README-DEPLOYMENT.md](../deploy/README-DEPLOYMENT.md)

```bash
cd deploy
cp config.sh.example config.sh  # Edit with SSH key path and DB password
./create-instances.sh           # Create infrastructure
./deploy.sh                     # Deploy application

# Management
./update.sh                     # Update services
./delete-instances.sh           # Cleanup
```

---

## Troubleshooting

| Problem | Solution |
|---------|----------|
| Docker won't start | `docker-compose logs` to check errors |
| Can't connect from Android | Use PC's network IP, not `localhost`; check firewall |
| Android export fails | Verify SDK/JDK paths; delete `app/android/build/` and retry |
| Export templates missing | Editor > Manage Export Templates > Download |

---

## Quick Reference

| File | Purpose |
|------|---------|
| `app/autoload/globals.gd` | Backend URLs |
| `deploy/config.sh` | OpenStack config |

**More info:** [Testing Guide](../testing/TESTING.md) · [Deployment Guide](../deploy/README-DEPLOYMENT.md) · [API Docs](http://localhost:8080/docs)
