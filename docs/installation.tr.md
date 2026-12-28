# Kurulum

Bu fork release, paket veya Homebrew cask'ı yayınlamaz. OpenRunner'ı kaynaktan derler ve `systemd`, `LaunchAgent` ve Windows servisi için kurulum script'leriyle kurarsınız. Asıl projenin indirilen dosyalarını veya Homebrew cask'ını kurmayın: bunlar bu fork'un kodu değildir.

## Binary'yi Edinme

Linux ve macOS'ta [bu fork'un](https://github.com/kayis-rahman/OpenRunner) bir checkout'unda, CI job'ı çalıştırmayan bir bilgisayarda ve hesapta [kilitli derlemeyi](https://github.com/kayis-rahman/OpenRunner/blob/main/FORK.md#the-locked-build) çalıştırın. Bu sayfadaki komutlar binary'yi `$HOME/openrunner-build/openrunner` yolunda bekler ve checkout içinden çalışır. Sunucu ayrı bir makineyse binary'yi oraya kopyalayın ve kurulum script'leri için aynı commit'i checkout edin.

Kilitli derleme Windows'u kapsamaz. Bkz. [Windows Binary'si](#windows-binarysi).

## Linux Paketleri (`.deb` ve `.rpm`)

Bu fork paket yayınlamaz. [`make packages`](#linux-paketlerini-derleme) paketleri `target/packages` dizininde derler; bunlar kilitli derlemeden gelmez. Paketle kurulumda başka dosya gerekmez, bu yüzden dağıtımınıza ve mimarinize uygun paketi sunucuya kopyalayıp kurun:

```sh
sudo apt install ./openrunner_<sürüm>_amd64.deb
sudo dnf install ./openrunner-<sürüm>-1.x86_64.rpm
```

Paket; kullanıcıyı, dizinleri, symlink'leri ve SELinux etiketlerini [`deploy/install.sh`](#deployinstallsh-neler-yapar) ile aynı şekilde kurar. Ardından servisi başlatır ve sunucu açılışında çalışacak şekilde etkinleştirir. Servis siz ilk kaydı ekleyene kadar bekler:

```sh
sudo -u openrunner openrunner configure --unattended --url https://github.com/<org>/<repo> --token <token> --registration <ad>
```

Paketler için `apt` veya `dnf` deposu ve imza yoktur.

- **Güncelleme**: `deploy/install.sh` betiğini yeni binary ile yeniden çalıştırın. Paketi değil binary'yi değiştirir. Bu yüzden `dpkg -l` ve `rpm -q` kurduğunuz paketin sürümünü göstermeye devam eder.
- **Yeni paket kurma**: Çalışan servis job'larının bitmesini bekler, sonra kendini yeni sürümle yeniden başlatır. Durdurduğunuz servis durmuş kalır. Paket, kurulu olan daha yeni bir sürümü değiştirmez.
- **Mevcut `deploy/install.sh` kurulumu**: Paketi bunun üzerine kurabilirsiniz. Kayıtlar ve ayarlar kalır. Paket, kendi unit'iyle aynı olan `/etc/systemd/system/openrunner.service` dosyasını siler. Değiştirdiğiniz bir unit'i korur.
- **Docker**: `openrunner` kullanıcısının `docker` grubuna eklenmesi için önce Docker'ı kurun. Docker'ı sonra kurarsanız [Sorun Giderme](updating-and-troubleshooting.tr.md) sayfasına bakın.
- **Host job'ları için `sudo`**: Kurulum script'i paketin içindedir. [Host Job'larında `sudo`](#host-joblarnda-sudo) bölümünde anlatılan seçeneği şu komutla açarsınız:

  ```sh
  sudo /usr/lib/openrunner/install.sh --binary /usr/local/bin/openrunner --version "$(sudo openrunner --version)" --unit-dir /usr/lib/systemd/system --host-sudo --apply
  sudo systemctl restart openrunner
  ```

### Paketi Kaldırma

Kaldırma işlemi servisi ve çalışan job'ları durdurur:

```sh
sudo apt remove openrunner
sudo dnf remove openrunner
```

Kayıtlar, anahtarlar, ayarlar, cache'ler ve job geçmişi `/var/lib/openrunner` ve `/etc/openrunner` dizinlerinde kalır. Sonraki kurulum bunları yeniden kullanır. Bunları da silmek için `sudo apt purge openrunner` komutunu verin. RPM paketlerinde purge yoktur, dizinleri elle silin:

```sh
sudo rm -r /var/lib/openrunner /etc/openrunner
```

`--host-sudo` seçeneğini açtıysanız `dnf remove` onun iki dosyasını da bırakır. Bunları [Host Job'larında `sudo`](#host-joblarnda-sudo) bölümündeki `rm` komutu siler.

Kayıtları önce GitHub'dan kaldırın. Bunu `openrunner remove` ile veya **Runners** sayfasında yaparsınız. Kaldırmazsanız GitHub onları çevrimdışı olarak listeler.

## Linux (`systemd`)

Binary'yi, dizinleri, config dosyasını ve `systemd` unit dosyasını kurmak için `deploy/install.sh` script'ini kullanın. Script varsayılan olarak dry-run modunda çalışır ve yalnız `--apply` verildiğinde diske yazar.

```sh
sudo deploy/install.sh --binary "$HOME/openrunner-build/openrunner" --version <sürüm> --apply
```

### `deploy/install.sh` Seçenekleri

| Seçenek             | Varsayılan                  | Amaç                                                                                                                                                            |
|---------------------|-----------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `--apply`           | Kapalı (dry-run)            | Dosya sistemi, kullanıcı, SELinux ve `systemd` değişikliklerini uygular                                                                                         |
| `--binary PATH`     | Zorunlu                     | Derlenmiş çalıştırılabilir `openrunner` binary yolu                                                                                                             |
| `--version VERSION` | Script varsayılanı          | `<data_dir>/versions/` altındaki alt dizin adı (`A-Za-z0-9._-`)                                                                                                 |
| `--config-dir DIR`  | `/etc/openrunner`           | `config.toml` dizini (`0750`, config dosyası `0600` ile yazılır)                                                                                                |
| `--data-dir DIR`    | `/var/lib/openrunner`       | `versions/`, `registrations/`, `work/`, `cache/`, `externals/` ve `pages/` dizini                                                                               |
| `--bin-link PATH`   | `/usr/local/bin/openrunner` | Kurulan sürümü gösteren `<data_dir>/versions/openrunner` symlink'ine symlink                                                                                    |
| `--unit-dir DIR`    | `/etc/systemd/system`       | `openrunner.service` hedef dizini                                                                                                                               |
| `--no-user`         | Kapalı                      | `openrunner` kullanıcısı oluşturmayı ve `chown` adımını atlar                                                                                                   |
| `--no-systemd`      | Kapalı                      | `openrunner.service` kopyalamayı ve `systemctl daemon-reload` adımını atlar                                                                                     |
| `--host-sudo`       | Kapalı                      | Host job'larının `sudo` çalıştırmasına izin verir: [Host Job'larında `sudo`](#host-joblarnda-sudo) bölümündeki sudoers kuralını ve unit drop-in dosyasını kurar |
| `--sudoers-dir DIR` | `/etc/sudoers.d`            | `--host-sudo` seçeneğinin yazdığı sudoers kuralının dizini                                                                                                      |

### `deploy/install.sh` Neler Yapar

1. `--apply --host-sudo` verildiyse hiçbir dosya yazılmadan önce üç denetim yapılır: `visudo` `PATH` içinde olmalıdır, `--sudoers-dir` dizini bulunmalıdır ve `visudo -cf -` kuralı kabul etmelidir. Bir denetim başarısız olursa script durur ve hiçbir dosya yazmaz.
2. `--no-user` verilmediyse `openrunner` sistem kullanıcısını ve grubunu (`<data_dir>` ev dizini, `/usr/sbin/nologin` shell) oluşturur.
3. Makinede `docker` grubu varsa `openrunner` kullanıcısını `docker` grubuna ekler. Docker isteğe bağlıdır; Docker olmayan makinelerde düz job'lar `auto` veya `host` modunda çalışmaya devam eder.
4. `<config_dir>`, `<data_dir>`, `<data_dir>/versions` ve `<data_dir>/versions/<sürüm>` dizinlerini `0750` izniyle oluşturur.
5. Binary'yi `<data_dir>/versions/<sürüm>/openrunner` konumuna atomik olarak (`0755`) kopyalar ve henüz yoksa başlangıç `<config_dir>/config.toml` (`0600`) dosyasını yazar.
6. SELinux enforcing çalışan makinelerde (`selinuxenabled` başarılıysa) `systemd`'nin sürüm dizinindeki binary'leri çalıştırabilmesi için `<data_dir>/versions` dizinini `bin_t` olarak etiketler. `root` olarak çalışırken `semanage` ve `restorecon` mevcutsa (`policycoreutils-python-utils`) kalıcı context kuralı ekleyip `restorecon -RF` çalıştırır; aksi halde `chcon -R -t bin_t` uygular.
7. `<data_dir>/versions/openrunner` symlink'ini kurulan binary'ye, `--bin-link` yolunu da bu symlink'e atomik olarak bağlar. `--bin-link` yolunun doğrudan bir sürümü gösterdiği kurulumlar bu düzene geçer.
8. `--host-sudo` verildiyse `<sudoers_dir>/openrunner` (`0440`) sudoers kuralını atomik olarak yazar.
9. `--no-systemd` verilmediyse `deploy/openrunner.service` dosyasını `--unit-dir` dizinine kurar ve `systemd` yapılandırmasını yeniden yükler. `--host-sudo` verildiyse yeniden yüklemeden önce `<unit_dir>/openrunner.service.d/host-sudo.conf` (`0644`) drop-in dosyasını yazar.

### Linux Üzerinde Kayıt ve Etkinleştirme

`openrunner` kullanıcısı olarak bir veya daha fazla hedef ekleyin, sonra servisi etkinleştirip başlatın:

```sh
sudo -u openrunner openrunner configure --unattended --url https://github.com/<org>/<repo> --token <token> --registration <ad>
sudo systemctl enable --now openrunner
```

Unit dosyası `ExecStart=/usr/local/bin/openrunner run` komutunu `openrunner:openrunner` kullanıcısıyla ve `ProtectSystem=strict`, `ProtectHome=true`, `ReadWritePaths=/var/lib/openrunner -/etc/openrunner`, `NoNewPrivileges=true`, `PrivateTmp=true` sertleştirmeleriyle çalıştırır. Özel bir `--config-dir`, `--data-dir` veya `--bin-link` seçerseniz kurulu `openrunner.service` dosyasını buna göre güncelleyin.

Çalışan servis, değişen unit dosyasını yalnızca `systemctl restart openrunner` komutundan sonra alır. Güncellemeden sonraki otomatik yeniden başlatma bunun için yeterli değildir. Sonraki bir çalıştırma unit dosyasını değiştirdiyse script bunu bildirir. `systemctl restart` çalışan job'ları durdurur, bu yüzden komutu job çalışmıyorken verin.

### Host Job'larında `sudo`

Host job'ları unit sandbox'ı içinde `openrunner` kullanıcısıyla çalışır. Kurulan unit ile `sudo`, `The "no new privileges" flag is set` hatasıyla başarısız olur. `/usr` gibi sistem yolları `root` için bile salt okunurdur. Bu yüzden host üzerinde paket kuran adımlar başarısız olur. Container job'ları etkilenmez, çünkü container'larını Docker unit dışında başlatır.

Host job'larının `sudo` çalıştırması için kurulum komutuna `--host-sudo` ekleyin:

```sh
sudo deploy/install.sh --binary "$HOME/openrunner-build/openrunner" --version <sürüm> --host-sudo --apply
sudo systemctl restart openrunner
```

Seçenek iki dosya yazar:

- `<sudoers_dir>/openrunner` (`0440`): `openrunner ALL=(ALL) NOPASSWD: ALL` kuralı.
- `<unit_dir>/openrunner.service.d/host-sudo.conf` (`0644`): `NoNewPrivileges`, `ProtectSystem`, `ProtectHome`, `ProtectKernelTunables`, `LockPersonality` ve `RestrictRealtime` ayarlarını `false` yapar. `User=` tanımlıyken son üç ayarın her biri de "no new privileges" flag'ini açar. Bu yüzden biri açık kaldığı sürece `sudo` başarısız olur. `PrivateTmp` ve `ProtectControlGroups` açık kalır.

Çalışan servis drop-in dosyasını yalnızca `systemctl restart openrunner` komutundan sonra alır. Bundan sonra host modundaki bir kaydın her job'ı her komutu `root` olarak çalıştırabilir. Bu yüzden seçeneği yalnızca güvenilir workflow'lar çalıştıran kayıtlar için kullanın.

`--host-sudo` olmadan yapılan sonraki bir `deploy/install.sh` çalıştırması (örneğin sürüm yükseltme) iki dosyayı korur. Paketle yapılan kurulum dahil, seçeneği kaldırmak için:

```sh
sudo rm -f /etc/sudoers.d/openrunner {/etc,/usr/lib}/systemd/system/openrunner.service.d/host-sudo.conf
sudo systemctl daemon-reload
sudo systemctl restart openrunner
```

## macOS (Apple Silicon, `LaunchAgent`)

OpenRunner'ı kullanıcı `LaunchAgent` servisi olarak kurmak için `deploy/install-macos.sh` script'ini kullanın. Script `--apply` verilmedikçe dry-run çalışır.

```sh
deploy/install-macos.sh --binary "$HOME/openrunner-build/openrunner" --version <sürüm> --apply
```

### `deploy/install-macos.sh` Seçenekleri

| Seçenek             | Varsayılan                      | Amaç                                                           |
|---------------------|---------------------------------|----------------------------------------------------------------|
| `--apply`           | Kapalı (dry-run)                | Binary, config, symlink, plist yazar ve `launchctl` ile yükler |
| `--binary PATH`     | Zorunlu                         | Apple Silicon `openrunner` binary yolu                         |
| `--version VERSION` | Script varsayılanı              | `<data_dir>/versions/` altındaki alt dizin adı                 |
| `--config-dir DIR`  | `$HOME/.config/openrunner`      | `config.toml` (`0600`) dizini                                  |
| `--data-dir DIR`    | `$HOME/.local/share/openrunner` | Runner veri dizini                                             |
| `--bin-link PATH`   | `$HOME/.local/bin/openrunner`   | Servisin başlatıldığı symlink yolu                             |
| `--agent-dir DIR`   | `$HOME/Library/LaunchAgents`    | `<label>.plist` hedef dizini                                   |
| `--log-dir DIR`     | `$HOME/Library/Logs/openrunner` | `openrunner.out.log` ve `openrunner.err.log` dizini            |
| `--label LABEL`     | `com.openrunner.agent`          | `LaunchAgent` label adı                                        |
| `--no-launchctl`    | Kapalı                          | `launchctl bootout` ve `launchctl bootstrap` adımlarını atlar  |

### macOS Üzerinde Kayıt ve Yönetim

`deploy/install-macos.sh` script'i `$HOME/.config/openrunner/config.toml` içine `data_dir` ve `bin_link` yazar ve `LaunchAgent` ortamında `OPENRUNNER_CONFIG` ayarlar. Manuel CLI komutlarında aynı config yolunu verin:

```sh
OPENRUNNER_CONFIG="$HOME/.config/openrunner/config.toml" "$HOME/.local/bin/openrunner" configure \
  --unattended \
  --url https://github.com/<org>/<repo> \
  --token <token> \
  --registration <ad>
```

Çalışan servis yeni kaydı birkaç saniye içinde alır, yeniden başlatma gerekmez.

Yararlı `LaunchAgent` komutları:

- Servisi yeniden başlatma: `launchctl kickstart -k "gui/$(id -u)/com.openrunner.agent"`
- Servisi durdurup kaldırma: `launchctl bootout "gui/$(id -u)/com.openrunner.agent"`
- Logları izleme: `tail -f "$HOME/Library/Logs/openrunner/openrunner.out.log" "$HOME/Library/Logs/openrunner/openrunner.err.log"`

## Windows

OpenRunner, Windows `x64` ve `arm64` üzerinde Windows servisi olarak çalışır. [Binary'yi derleyin](#windows-binarysi), ardından checkout içinde PowerShell'i yönetici olarak açın. Komutlar `x64` binary'sini gösterir; `arm64` için yolda `aarch64-pc-windows-msvc` kullanın:

```powershell
powershell -ExecutionPolicy Bypass -File .\deploy\install.ps1 -Binary .\target\x86_64-pc-windows-msvc\release\openrunner.exe -Version <sürüm>
powershell -ExecutionPolicy Bypass -File .\deploy\install.ps1 -Binary .\target\x86_64-pc-windows-msvc\release\openrunner.exe -Version <sürüm> -Apply
```

İlk komut yalnızca yapılacak işlemleri yazar. İkinci komut OpenRunner'ı kurar ve servisi başlatır. Servis, siz ilk kaydı ekleyene kadar bekler. `openrunner` komutunun bulunması için yönetici olarak yeni bir PowerShell penceresi açın:

```powershell
openrunner configure --unattended --url https://github.com/<org>/<repo> --token <token> --registration <ad>
```

Bütün `openrunner` komutlarını yönetici olarak çalıştırın, çünkü diğer kullanıcılar servisin dosyalarını okuyamaz.

### `install.ps1` Seçenekleri

| Seçenek              | Varsayılan                    | Amaç                                                                         |
|----------------------|-------------------------------|------------------------------------------------------------------------------|
| `-Apply`             | Kapalı (dry-run)              | Değişiklikleri sisteme uygular                                               |
| `-Binary PATH`       | Zorunlu                       | `openrunner` binary yolu                                                     |
| `-Version VERSION`   | Script varsayılanı            | `<data_dir>\versions\` altındaki alt dizin adı                               |
| `-ConfigDir DIR`     | `C:\ProgramData\openrunner`   | `config.toml` dosyasının ve servis log'unun dizini                           |
| `-DataDir DIR`       | `C:\ProgramData\openrunner`   | Veri dizini                                                                  |
| `-BinDir DIR`        | `C:\Program Files\OpenRunner` | `openrunner` komutunun dizini. Script bu dizini `PATH`'e ekler               |
| `-Account NAME`      | `NT AUTHORITY\NetworkService` | Servisi ve job'ları çalıştıran hesap. Sonraki çalıştırma kurulu hesabı korur |
| `-Password PASSWORD` | Gerektiğinde sorulur          | Hesabın parolası, PowerShell `SecureString` olarak                           |
| `-NoService`         | Kapalı                        | Servisi, Olay Günlüğü kaynağını ve `PATH` adımını atlar                      |

### `install.ps1` Ne Yapar

1. Başka bir hesabın dosyalarını içeren veri veya config dizinini reddeder.
2. Veri ve config dizinlerine yalnızca servis hesabının, `SYSTEM`'in ve yöneticilerin erişmesine izin verir. Altlarındaki bütün dosyalar bu izni devralır.
3. Binary'yi `<data_dir>\versions\<sürüm>\openrunner.exe` yoluna kurar ve `<data_dir>\versions\current` dizin junction'ını ona yönlendirir.
4. `C:\Program Files\OpenRunner\openrunner.exe` symlink'ini bu binary'ye bağlar ve dizini `PATH`'e ekler. Bu dizine yalnızca yöneticiler yazabilir.
5. `config.toml` yoksa bir başlangıç dosyası yazar.
6. `openrunner` servisini gecikmeli otomatik başlatma ile kurar. Bir hatadan sonra Windows servisi yeniden başlatır.
7. Servis için `PSExecutionPolicyPreference=RemoteSigned` ayarlar. Windows 10 ve 11 varsayılan olarak PowerShell script'i çalıştırmaz. Bu ayar olmasa `shell` belirtmeyen her `run` adımı hata verir. Ayar, job'ların dışındaki PowerShell'i değiştirmez.

### Servisin Hesabı

Job'lar servis hesabının yetkileriyle çalışır. `NT AUTHORITY\NetworkService` hesabının yetkisi azdır ve parolası yoktur. Bu hesap `C:\Program Files` dizinine yazamaz. Yalnızca sizin kullanıcınız için kurulu araçları da görmez, örneğin profilinizdeki Rust toolchain'i. Başka bir hesap kullanmak için önce çalışan job'ların bitmesini bekleyin, çünkü script eski hesabın yetkisini hemen kaldırır. Ardından script'i yeniden çalıştırın ve servisi yeniden başlatın:

```powershell
powershell -ExecutionPolicy Bypass -File .\deploy\install.ps1 -Binary .\target\x86_64-pc-windows-msvc\release\openrunner.exe -Version <sürüm> -Account .\<kullanıcı> -Apply
Restart-Service openrunner
```

### Windows'ta Job'lar İçin Araçlar

- **Git**: Git for Windows'u varsayılan dizinine kurun. `actions/checkout` onu kullanır. `actions/cache` de cache kaydetmek için Git'in `gzip` programına ihtiyaç duyar. OpenRunner, `C:\Program Files\Git\usr\bin` dizinini her job'ın `PATH`'inin sonuna ekler, bu yüzden sizin ayar yapmanız gerekmez. Bilgisayarın `PATH`'i değişmez.
- **`actions/setup-dotnet`**: Action, .NET'i varsayılan olarak `C:\Program Files` altına kurar. Varsayılan servis hesabı oraya yazamaz. Adıma `DOTNET_INSTALL_DIR` değişkenini verin, örneğin `${{ runner.temp }}\dotnet`.
- **Script içinde ASCII dışı harfler**: Windows PowerShell 5.1, byte order mark içermeyen bir script'i sistemin kod sayfasıyla okur. Böyle metinleri `env` ile verin veya PowerShell 7'yi kurun. `shell` belirtmeyen adımlar o zaman PowerShell 7 kullanır.
- **Container'lar**: `container:`, `services:` ve Docker action'ları Windows'ta çalışmaz. Bkz. [Çalışma Modları](execution-modes.tr.md).

### Servisi Yönetme

```powershell
Restart-Service openrunner
Stop-Service openrunner
Get-Content C:\ProgramData\openrunner\logs\openrunner.log -Encoding UTF8 -Tail 50 -Wait
```

`Restart-Service` ve `Stop-Service` çalışan job'ları durdurur. Servis başlayamazsa nedeni **Uygulama** olay günlüğünde, `OpenRunner` kaynağı altında da yazar.

### OpenRunner'ı Windows'tan Kaldırma

Kayıtları önce GitHub'dan kaldırın. Bunu `openrunner remove` ile veya **Runners** sayfasında yaparsınız. Ardından yönetici olarak açtığınız PowerShell'de şu komutları çalıştırın:

```powershell
Stop-Service openrunner
sc.exe delete openrunner
Remove-Item HKLM:\SYSTEM\CurrentControlSet\Services\EventLog\Application\OpenRunner
cmd /c rmdir /s /q "C:\Program Files\OpenRunner"
```

Kayıtlar, anahtarlar, ayarlar, cache'ler ve job geçmişi `C:\ProgramData\openrunner` dizininde kalır. Sonraki kurulum bunları yeniden kullanır. Bunları da silmek için `cmd /c rmdir /s /q C:\ProgramData\openrunner` komutunu çalıştırın. Son olarak sistemin ortam değişkenlerinde `PATH`'ten `C:\Program Files\OpenRunner` dizinini çıkarın.

## Kaynaktan Derleme

OpenRunner, Rust toolchain sürümünü `rust-toolchain.toml` ile sabitler ve derleme sırasında statik ICU4C kütüphanesini (`crates/openrunner-icu`) build eder.

### Host Build ve Test Paketi

```sh
make build
make check
```

`make check` komutu biçim kontrolü (`cargo fmt --all --check`), Clippy (`-D warnings`), tüm workspace testleri, web arayüzü script'lerinin testleri (`node --test`, Node.js 22.7 veya üstü), cyclomatic complexity denetimi (`lizard -C 10`) ve capture aracı kontrollerini (`ruff`, Python `unittest`, `pyright`) çalıştırır.

### Statik Linux Binary'leri (`x64` ve `arm64`)

```sh
make musl
```

`make musl` hedefi için `cargo-zigbuild` ve `tools/icu/build.sh` içindeki `zig_pin` sürümü gerekir (`uv tool install ziglang==<zig_pin>`, veya bu paketi taşıyan python yolunu `ZIG_PYTHON` ile verin). Mutlaka sabitlenen Zig sürümünü kullanın; çünkü daha yeni Zig sürümlerinin musl hedeflerine verdiği malloc boşaltılan heap sayfalarını geri tutar ve runner belleği her job sonrasında büyür.

### Linux Paketlerini Derleme

```sh
make musl
make packages
```

`make packages`, `make musl` binary'lerini `target/packages` altında `.deb` ve `.rpm` dosyalarına koyar. Ardından kendi mimarinizin paketlerini Ubuntu ve AlmaLinux container'larında kurar, yeniden kurar ve kaldırır. Bu yüzden Docker gerekir. `nfpm` aracını sabit bir sürümde indirir ve SHA-256 değerini denetler.

### Windows Binary'si

Bu kilitli derleme değildir. Git, `rust-toolchain.toml` dosyasının sabitlediği Rust sürümü, Visual C++ build tools, `C:\msys64` dizininde MSYS2, `PATH` üzerinde `python3` ve [AWS-LC'nin Windows'ta gerektirdikleri](https://aws.github.io/aws-lc-rs/requirements/windows.html) gerekir. [Bu fork'un](https://github.com/kayis-rahman/OpenRunner) bir checkout'unda `x64` için çalıştırın:

```bat
tools\icu\build-msvc.cmd x64 x86_64-pc-windows-msvc
cargo build --release --locked --target x86_64-pc-windows-msvc
```

`arm64` için ilk komuta `arm64 aarch64-pc-windows-msvc`, ikinciye `aarch64-pc-windows-msvc` verin.

### Apple Silicon macOS Binary'si

Apple Silicon macOS makinede doğrudan çalıştırın:

```sh
tools/icu/build.sh aarch64-apple-darwin
cargo build --release --target aarch64-apple-darwin
```
