# mistah

> *mistah* (maya yucateco): «él que barre», del verbo *mis* (barrer).

CLI open-source para macOS, Windows y Linux que recupera los gigabytes
que tu equipo acumula con el tiempo: papelera/Recycle Bin, cachés de
apps, navegadores, y (en macOS) backups viejos de iPhone, snapshots de
Time Machine, adjuntos de Mail. Si además eres desarrollador, también
limpia tus cachés de dev (npm, Docker, Xcode/JetBrains…). Cero
telemetría. Código auditable. MIT.

🌐 https://mistah.sistematlan.com

## Instalación

### macOS — Homebrew (recomendado)

```sh
brew tap sistematlan/tools
brew install mistah
```

El tap (`sistematlan/homebrew-tools`) se actualiza automáticamente en
cada release, así que `brew upgrade mistah` siempre te deja en la
última versión.

Como es un tap de terceros (no `homebrew/cask` oficial), Homebrew te
pedirá confiar en él la primera vez:

```sh
brew trust sistematlan/tools
```

Lee la [fórmula del cask](https://github.com/sistematlan/homebrew-tools/blob/main/Casks/mistah.rb)
antes de confiar si quieres verificar qué hace exactamente (solo
descarga el binario y quita el flag de cuarentena de macOS — el mismo
paso que `install.sh` hace para el flujo `curl | sh`).

### macOS y Linux — curl | sh

```sh
curl -fsSL https://mistah.sistematlan.com/install.sh | sh
```

El script detecta tu sistema y arquitectura (macOS `arm64`/`amd64`,
Linux `amd64`/`arm64`), descarga el binario de la última release de GitHub,
verifica su hash criptográfico **SHA-256** contra `checksums.txt` y lo coloca
en `/usr/local/bin/mistah`.

Lee `install.sh` antes de ejecutarlo si tienes dudas — son ~220 líneas de
shell POSIX sin sorpresas. Funciona igual dentro de WSL (Windows
Subsystem for Linux): ahí `uname` reporta `Linux`, así que el script
instala el binario Linux normal, no el `.exe` de Windows.

### Linux — paquete nativo (.deb / .rpm)

Cada release incluye paquetes `.deb` (Debian/Ubuntu) y `.rpm`
(Fedora/RHEL/openSUSE) como asset directo — sin repo APT/YUM propio
todavía, así que no hay `apt install mistah` desde un repositorio de
terceros. Descarga el archivo correspondiente desde la
[última release](https://github.com/sistematlan/mistah/releases/latest)
e instala:

```sh
# Debian / Ubuntu
sudo dpkg -i mistah_<versión>_amd64.deb

# Fedora / RHEL / openSUSE
sudo rpm -i mistah-<versión>-1.x86_64.rpm
```

Ninguno de los dos está firmado con GPG — mismo modelo de confianza
que el `.tar.gz`/`.zip` sin firma que ya se documenta arriba: revisa
el código, confía, e instala explícitamente.

### Con Go (cualquier plataforma)

Si ya tienes Go 1.26+ instalado, esta es la forma más directa —
descarga, compila y coloca el binario en `$(go env GOPATH)/bin` sin
pasar por `curl | sh` ni por GitHub Releases:

```sh
go install github.com/sistematlan/mistah@latest
```

Cambia `@latest` por un tag (`@v0.5.0`) para fijar una versión
específica. `mistah version` te confirma qué compilaste.

### Windows — Scoop (recomendado)

```powershell
scoop bucket add sistematlan https://github.com/sistematlan/scoop-bucket
scoop install mistah
```

El bucket (`sistematlan/scoop-bucket`) se actualiza automáticamente en
cada release, así que `scoop update mistah` siempre te deja en la
última versión.

### Windows — descarga manual

Descarga `mistah_<versión>_windows_amd64.zip` desde
[GitHub Releases](https://github.com/sistematlan/mistah/releases),
extrae `mistah.exe` y colócalo donde prefieras (o en una carpeta que
esté en tu `PATH`, ej. `C:\Windows` o una carpeta propia agregada al
PATH del sistema).

Sin firma de código (verás el aviso de SmartScreen "editor desconocido"
la primera vez; puedes revisar el código fuente antes de confiar en él).

> **¿Usas WSL?** Ese es un entorno Linux dentro de Windows — usa el
> instalador de macOS/Linux de arriba (`curl ... | sh`) dentro de la
> terminal de WSL, no el `.zip`/Scoop de Windows. Esos dos son para
> PowerShell/cmd.exe nativo.

## Uso rápido

```sh
mistah                          # interfaz interactiva pantalla completa (teclado + mouse, temas Tropical / Turbo Pascal)
mistah --classic                # asistente clásico línea por línea en texto plano
mistah scan                     # escaneo informativo por categoría, no borra nada
mistah scan --json              # salida JSON estructurada (disponible en todos los comandos)
mistah projects                 # analiza repos git y peso de node_modules/artefactos
mistah clean --dry-run          # ver qué se borraría (solo caches dev)
mistah clean --include-projects # incluye node_modules/build de proyectos inactivos (>45d)
mistah clean                    # interactivo, ítem por ítem
mistah clean --include-system   # también papelera/Recycle Bin, cachés de apps, snapshots, logs
mistah clean --all              # todas las categorías (= wizard Profundo)
mistah update                   # busca versión nueva y actualiza vía Homebrew, Scoop o binario SHA-256
mistah update --check           # solo consulta si hay actualización disponible (sin instalar)
mistah shortcut                 # instala el ícono de Mistah (Spotlight/Launchpad en Mac, Menú Inicio en Windows, App Grid en Linux)
mistah shortcut --remove        # elimina el ícono de acceso directo
mistah --help                   # ayuda completa (bilingüe automática ES / EN)
```

> **En Windows:** `mistah.exe` incluye el ícono de la escoba embebido de fábrica y puedes abrirlo con **doble clic directo** desde el Explorador de Archivos (o agregarlo al Menú Inicio con `mistah shortcut` o la tecla `I`).

### Niveles del wizard

| Nivel | Qué incluye |
|---|---|
| **Ligera** | Cachés de apps (Spotify, Slack, navegadores), papelera/Recycle Bin, miniaturas (QuickLook en macOS / thumbcache en Windows y Linux), adjuntos de Mail (macOS), firmware iOS redundante, cachés seguros de dev |
| **Estándar** | + snapshots de Time Machine (macOS), logs y reportes de fallos (macOS), archivos temporales de `%TEMP%`/`/tmp` (Windows/Linux). Para devs: Docker prune, JetBrains, artefactos de Xcode (macOS) |
| **Profunda** | + datos huérfanos, candidatos en Downloads, backups de iPhone/iPad, simuladores Xcode obsoletos (macOS). Pregunta por cada archivo que pueda ser tuyo |

El wizard detecta automáticamente si tienes herramientas de desarrollo y
ajusta lo que muestra. Un usuario sin entorno de dev nunca ve "Docker prune".

### Qué detecta

**Para cualquier Mac, PC Windows o máquina Linux:**

| Categoría | macOS | Windows | Linux |
|---|---|---|---|
| 🗑️ Papelera | `~/.Trash` (vaciado, no borra la carpeta) | Recycle Bin (vía `SHEmptyRecycleBinW`) | `~/.local/share/Trash` (spec freedesktop.org) |
| 📱 Backups de iPhone/iPad | `MobileSync/Backup` — suelen ser 4-15 GB cada uno | Igual, bajo la ruta de iTunes/Apple Devices | *(sin cliente oficial; sin equivalente)* |
| 🎵 Cachés de apps y creadores | Spotify, Slack, Discord, Telegram, Zoom, Teams, Notion, Figma, Adobe Media Cache, Steam, Canva, Postman | Igual + Epic Games Launcher, CapCut, OBS Studio | Igual + cachés aisladas de apps **Flatpak** (`~/.var/app/*/cache`) |
| 🌐 Cachés de navegadores | Chrome, Safari, Firefox, Brave, Edge | Chrome, Edge, Brave | Chrome, Chromium, Brave, Edge |
| 🎮 Cachés gráficos (GPU Shaders) | — | DirectX (`D3DSCache`), NVIDIA (`DXCache`/`GLCache`), AMD Radeon | Mesa / Vulkan (`mesa_shader_cache`), NVIDIA (`~/.nv`) |
| ⏱️ Snapshots de Time Machine | snapshots locales que macOS retiene | *(sin equivalente; VSS requiere admin)* | *(sin equivalente; btrfs/LVM son admin-managed)* |
| 📨 Adjuntos de Mail | descargas que Mail.app vuelve a bajar | *(sin equivalente directo con Outlook aún)* | *(sin app de correo estándar)* |
| 💬 Adjuntos de iMessage | fotos/videos de chats >6 meses | *(iMessage no existe fuera de Apple)* | *(iMessage no existe fuera de Apple)* |
| 🖼️ Miniaturas | caché de QuickLook | `thumbcache_*.db` del Explorador | `~/.cache/thumbnails` (GNOME/KDE) |
| 📦 Actualizaciones iOS (.ipsw) | firmware que Apple re-sirve | Igual | *(sin cliente oficial; sin equivalente)* |
| 📋 Logs y crash reports | logs viejos + reportes >30 días | Volcados `CrashDumps` y archivos de Windows Error Reporting (`WER`) | *(varía por distro)* |
| 🧹 Archivos temporales | — | `%TEMP%` (>7 días) | `/tmp`, solo archivos propios (>7 días) |
| 📇 Apps instaladas | bundles `.app` | Registro de Windows (`Uninstall`) | archivos `.desktop` (freedesktop.org) |

**Para desarrolladores (todas las plataformas):**

| Categoría | Detalle |
|---|---|
| 🧹 Cachés de dev | npm, pnpm, yarn, pip, uv, Cargo, Go, Composer, node-gyp — más NuGet en Windows |
| 🐳 Docker | `docker system prune` (sin tocar volúmenes) — CLI idéntica en las tres plataformas |
| 🛠️ Xcode | DerivedData, Archives, DeviceSupport, simuladores obsoletos — *macOS únicamente* |
| 💡 JetBrains | cachés de IDEs (`~/Library/Application Support/JetBrains` en macOS, `%LOCALAPPDATA%\JetBrains` en Windows, `~/.cache/JetBrains` en Linux) |
| 🧠 Downloads | instaladores duplicados, ZIPs ya extraídos, dumps viejos, proyectos abandonados con node_modules |

## Características

- 🧹 30+ detectores entre sistema, dispositivos, apps y dev tools
- 🖥️ Multiplataforma: macOS, Windows y Linux desde un mismo binario Go, con detectores nativos por plataforma (nada de WSL como dependencia ni emulación)
- 🛡️ Doble barrera de seguridad: `SafeRoots` (solo borra dentro de `$HOME`/perfil de usuario y el directorio temporal del sistema) + `OffLimits` (jamás toca Documentos, Fotos, Escritorio, iCloud/Credential Manager, `.ssh`/`.gnupg`…)
- ✋ Los datos que pueden ser tuyos (backups, papelera, dumps) requieren confirmación por ítem, incluso en el wizard
- 🌐 Bilingüe — autodetecta `$LANG` (es / en)
- 🔒 Cero telemetría, cero red, cero analytics

## Construir desde código

```sh
git clone https://github.com/sistematlan/mistah.git
cd mistah
make build
./bin/mistah
```

Requiere Go 1.26+.

### Compilar para otra plataforma (cross-compile)

Go hace esto trivial sin herramientas extra:

```sh
GOOS=windows GOARCH=amd64 go build -o mistah.exe .
GOOS=darwin  GOARCH=arm64 go build -o mistah-mac .
GOOS=linux   GOARCH=amd64 go build -o mistah-linux .
```

## Roadmap

Ver [BACKLOG.md](BACKLOG.md). En curso:

- `mistah report --json` para integración con scripts
- Detección de duplicados (fotos, PDFs) — evaluando
- Apple notarization para que Gatekeeper no se queje al primer arranque
- Firma de código para Windows (evitar el aviso de SmartScreen)
- Detector de caché de Firefox en Windows/Linux (requiere leer `profiles.ini`, ver BACKLOG.md)
- Empaquetado nativo: winget/Scoop (Windows), .deb/.rpm o AUR (Linux)

## Contribuir

PRs y reports bienvenidos. Antes de PRs grandes:

1. Abre un issue describiendo el cambio.
2. `make test` debe pasar.
3. Sigue el estilo Go idiomático del repo (errores explícitos, paquetes pequeños, sin globals).
4. Si tu cambio toca un detector o remover, revisa si necesita una
   variante `_darwin.go` / `_windows.go` / `_linux.go` — ver la nota de
   arquitectura al inicio de `internal/cleaner/cleaner.go` y
   `internal/system/system.go`.

## Licencia

MIT. Ver [LICENSE](LICENSE).

## Créditos

Construido por [@chrisherlan](https://github.com/chrisherlan) en México,
bajo el paraguas de [sistematlan](https://sistematlan.com).
