# Güncelleme ve Sorun Giderme

OpenRunner'ın bu sürümü kendini hiç güncellemez. Yeni sürümü siz derler ve kurarsınız.

## OpenRunner Güncelleme

`openrunner update` komutu, güncelleme düğmesi ve otomatik güncelleme yoktur. Yeni sürümü [kilitli derleme](../FORK.md#the-locked-build) bölümünde anlatıldığı gibi derleyin. Ardından sisteminizin kurulum betiğini `--binary` ve derlemenin yazdığı dosyayla çalıştırın.

### Güncellemeden Sonra Servisi Yeniden Başlatma

Güncellemeden sonra servisi elle yeniden başlatmanız gerekmez. Çalışan servis `bin_link` yolunu 5 saniyede bir denetler. Bu yola başka bir binary kurulduğunda, örneğin kurulum betiği yeniden çalıştırıldığında, servis şu adımları uygular:

1. Yeni job almaz. GitHub boştaki kayıtları çevrimdışı gösterir.
2. Çalışan job'ların bitmesini bekler. Süre sınırı yoktur. Bu sırada bir job'ı GitHub üzerinden iptal edebilirsiniz.
3. Aynı process ID ile yeni sürümde kendini yeniden başlatır. Bütün kayıtlar tekrar çevrimiçi olur.

Boştaki kayıtlar, en uzun süren job bitene kadar çevrimdışı kalır. Bekleme sırasında servisi durdurursanız servis çalışan job'ları durdurur ve kendini yeniden başlatmaz.

Otomatik yeniden başlatma yalnızca servis `bin_link` üzerinden başlatıldıysa çalışır. Kurulan `systemd` unit'i ve `LaunchAgent` servisi böyle başlatır. Bekleme başladığında servis log'unda `A new version is installed.` satırı görünür. Bu satır güncellemeden sonraki 10 saniye içinde görünmezse çalışan sürümde otomatik yeniden başlatma yoktur. Bu durumda çalışan job yokken servisi bir kez elle yeniden başlatın:

=== "Linux (`systemd`)"

    ```sh
    sudo systemctl restart openrunner
    ```

=== "macOS (`LaunchAgent`)"

    ```sh
    launchctl kickstart -k "gui/$(id -u)/com.openrunner.agent"
    ```

=== "Windows"

    ```powershell
    Restart-Service openrunner
    ```

## Sorun Giderme

Önce [`openrunner doctor`](cli.tr.md#openrunner-doctor) komutunu çalıştırın. Komut ayarları, Docker'ı, SELinux'u, GitHub bağlantısını ve her kaydı denetler, bulduğu her sorunun nedenini yazar:

```sh
sudo -u openrunner openrunner doctor
```

### `Container operations are disabled in host execution mode` veya `Container operations are only supported on Linux runners`

- **Neden**: `execution_mode = "host"` aktifken veya Windows'taki bir kayıtta job bir `container:`, `services:` ya da Docker action adımı kullanmıştır. Windows container'ları her modda reddeder.
- **Çözüm**: Docker kurulu Linux sistemlerde (global veya `[registrations.<ad>]` altında) `execution_mode = "auto"` ya da `"container"` ayarlayın; container işleri için workflow'da Linux runner label'ı (`[self-hosted, Linux, openrunner]`) hedefleyin.

### Docker soket izin hatası (`permission denied`)

- **Neden**: Linux'ta `openrunner` kullanıcısı `docker` grubunda değildir veya Docker `deploy/install.sh` çalıştırıldıktan sonra kurulmuştur.
- **Çözüm**: Kullanıcıyı gruba ekleyip servisi yeniden başlatın:
  ```sh
  sudo usermod -aG docker openrunner
  sudo systemctl restart openrunner
  ```

### SELinux `systemd` üzerinden binary çalıştırmayı engelliyor

- **Neden**: SELinux enforcing sistemlerde `<data_dir>/versions` dizini `bin_t` etiketine sahip değildir (örneğin `data_dir` özel bir dizine taşınmışsa).
- **Çözüm**: Kalıcı `bin_t` etiketi uygulayın:
  ```sh
  sudo semanage fcontext -a -t bin_t '/var/lib/openrunner/versions(/.*)?'
  sudo restorecon -RF /var/lib/openrunner/versions
  ```

### Windows'ta `running scripts is disabled on this system` hatası

- **Neden**: Windows 10 ve 11 varsayılan olarak PowerShell script'i çalıştırmaz. `install.ps1` servis için bu izni verir, ancak kurumunuzun politikası önce gelir. Bu izni olmayan bir servis `install.ps1` ile kurulmamıştır.
- **Çözüm**: `install.ps1` script'ini `-Apply` ile yeniden çalıştırın ve çalışan job yokken servisi yeniden başlatın. Script'leri bir politika yasaklıyorsa politikanın yöneticisine başvurun veya adımlarda `shell: cmd` ya da `shell: bash` kullanın.

### Kayıt sırasında aynı runner adı zaten var hatası

- **Neden**: GitHub üzerinde aynı hedef altında aynı isimle aktif bir runner kaydı bulunmaktadır.
- **Çözüm**: `openrunner configure` komutuna `--replace` verin veya benzersiz bir `--name <runner-adı>` ve `--registration <dizin-adı>` kullanın.

### `ALL_PROXY` ayarının okunmaması

- **Neden**: OpenRunner `https_proxy`/`HTTPS_PROXY`, `http_proxy`/`HTTP_PROXY` ve `no_proxy`/`NO_PROXY` değişkenlerini okur; `ALL_PROXY` değişkenini bilinçli olarak yok sayar.
- **Çözüm**: Servis ortamında `https_proxy` ve `http_proxy` (gerekirse `no_proxy`) tanımlayın.

### `LaunchAgent` manuel `config.toml` değişikliklerini görmüyor

- **Neden**: CLI komutları `OPENRUNNER_CONFIG="$HOME/.config/openrunner/config.toml"` verilmeden çalıştırılmıştır; bu durumda CLI varsayılan `/etc/openrunner/config.toml` yolunu okur.
- **Çözüm**: macOS `LaunchAgent` kurulumlarında `configure`, `remove`, `reload`, `list`, `status`, `doctor`, `settings` ve `set` çalıştırırken her zaman `OPENRUNNER_CONFIG="$HOME/.config/openrunner/config.toml"` belirtin. Homebrew'un kurduğu `openrunner` komutu bunu kendisi yapar.

### `Fork pull request jobs are disabled for this registration.`

- **Neden**: Kayıt adı `fork_pull_requests_disabled` (`OPENRUNNER_FORK_PULL_REQUESTS_DISABLED`) listesindedir ve tetiklenen pull request bir fork üzerinden gelmektedir.
- **Çözüm**: Bu koruma yapılandırıldığı gibi çalışmaktadır. Yalnızca o kayıtta dış fork workflow'larına güveniyorsanız kayıt adını listeden çıkarın.
