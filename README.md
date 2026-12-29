# URL Shortener with Go

Uzun bağlantıları 8 karakterlik kısa bağlantılara dönüştüren bir web servisi. HTTP katmanı **Gin web framework** ile yazılmıştır; bağlantılar Redis üzerinde saklanır.

## Kullanılan Teknolojiler

| Teknoloji | Görevi |
| --- | --- |
| Go | Programlama dili |
| Gin | Yönlendirme (routing), JSON istek doğrulama ve HTTP yanıtları |
| Redis | Kısa kod ile uzun adres eşleşmelerinin saklanması |
| SHA-256 ve Base58 | Kısa kodun üretilmesi |

## Nasıl Çalışır

1. Uzun adres ve kullanıcı kimliği birleştirilip SHA-256 ile özetlenir.
2. Özetten elde edilen sayı Base58 ile kodlanır ve ilk 8 karakteri kısa kod olur.
3. Eşleşme Redis'e 6 saat geçerli olacak şekilde kaydedilir.
4. Kısa bağlantı açıldığında kullanıcı uzun adrese yönlendirilir.

## Kurulum

Go 1.27.2 veya üzeri ve `localhost:6379` adresinde çalışan, parolasız bir Redis gerekir.

```bash
go run .
```

Uygulama `http://localhost:9808` adresinde açılır.

## API

| Metot | Adres | Açıklama |
| --- | --- | --- |
| GET | `/` | Web arayüzü |
| POST | `/create-short-url` | Kısa bağlantı oluşturur |
| GET | `/:shortUrl` | Uzun adrese yönlendirir (302) |

`/create-short-url` isteğinin JSON gövdesi:

| Alan | Zorunlu | Açıklama |
| --- | --- | --- |
| `long_url` | Evet | Kısaltılacak adres |
| `user_id` | Evet | Kullanıcı kimliği |

Örnek yanıt:

```json
{
  "message": "short url created successfully",
  "short_url": "http://localhost:9808/jTa4L57P"
}
```

## Testler

Depolama testleri için Redis'in çalışıyor olması gerekir.

```bash
go test ./...
```

