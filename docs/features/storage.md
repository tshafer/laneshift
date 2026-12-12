# 28. Storage and uploads

A lane reads and writes the same files Laravel does. `laneshift:export-config` copies your `config/filesystems.php` disks into the lane config (secrets included, file mode `0600`), and the lane opens a disk by name.

```json
"disks": {
  "uploads": {"driver": "local", "root": "/srv/app/storage/app/public", "url": "https://example.com/storage", "visibility": "public"},
  "s3":      {"driver": "s3", "bucket": "my-bucket", "region": "eu-west-1", "key": "AKIA…", "secret": "…"}
}
```

Paths follow Flysystem: relative to the disk root, `a//b` and `./a` are tidied, `..` that would leave the root is an error, control characters are rejected.

::: code-group
```php [PHP]
$disk = Storage::disk('uploads');
$disk->put('reports/q3.csv', $csv);
$disk->exists('reports/q3.csv');
$disk->temporaryUrl('reports/q3.csv', now()->addMinutes(5));
$path = $request->file('avatar')->store('avatars', 'uploads');
```
```rust [Rust]
// Same shape, snake_case (contract §28).
let disk = storage.disk("uploads")?;
disk.put("reports/q3.csv", csv, opts).await?;
disk.exists("reports/q3.csv").await?;
disk.temporary_url("reports/q3.csv", expires).await?;
let path = Upload::from_multipart(request, "avatar").await?;
```
```go [Go]
st := laneshift.NewStorage(cfg)
disk, _ := st.Disk("uploads")
disk.Put(ctx, "reports/q3.csv", csv, nil)
ok, _ := disk.Exists(ctx, "reports/q3.csv")
u, _ := disk.TemporaryURL(ctx, "reports/q3.csv", time.Now().Add(5*time.Minute))

// $request->file('avatar')->store('avatars', 'uploads')
path, err := laneshift.Upload{Disk: disk, Dir: "avatars"}.FromMultipart(ctx, r, "avatar")
```
:::

The other calls are `Get`, `Delete`, `Size`, `List(dir)` and `URL(path)`.

## Temporary URLs

* **S3** disks return a SigV4 presigned URL, byte for byte what the AWS SDK for PHP (and so Laravel) produces. Works with a custom `endpoint` and `use_path_style_endpoint` (MinIO and friends). Large `Put`s go out as a multipart upload (16 MiB threshold, 8 MiB parts, aborted if a part fails).
* **Local** disks return a Laravel signed URL (`?expires=…&signature=…`, HMAC-SHA256 with `APP_KEY`) under the disk's serve path (`/storage/...`, or the path of the disk's `url`). `Disk.ServeHTTP` serves such a disk: public disks are open, private ones need a valid, unexpired signature (previous keys from `APP_PREVIOUS_KEYS` are accepted).

## Uploads

`Upload.FromMultipart` stores the file under a random 40-character name plus the extension, like `UploadedFile::store`, and returns the stored path. Two things it does not take on trust:

* The client's `Content-Type` is ignored. The stored type comes from the extension (or the bytes) and only passive types (images, PDF, plain text, CSV, JSON, archives, audio and video) are kept; anything else, including HTML, SVG and any XML, is stored as `application/octet-stream`.
* `Upload.MaxSize` rejects oversize files and `Upload.AllowedExtensions` limits the extensions.

## Tested against

Local URLs, `url()` and path normalisation are compared with real Laravel and Flysystem output. S3 presigned URLs and header signing are compared with `aws-sdk-php`. The S3 operations (put, get, head, delete, paginated list, multipart) run against an in-process fake that re-derives every SigV4 signature itself; MinIO was not available when this was written.

## Rust lane notes: uploads are not trusted

`Upload::from_multipart` stores `<dir>/<40 random chars>.<ext>`. The extension and the stored `Content-Type` come from the file's **content** (png, jpg, gif, webp, pdf, zip, or `txt` for plain text; anything else gets none), never from the client's file name or header, so a `.php` or `.html` name cannot reach the disk. The caller still limits the body size and checks the type it wants (the demo accepts images only).

## Signed local URLs

`temporary_url` on a local disk appends `?expires=<unix>&signature=<hmac_sha256(url, APP_KEY)>`. `verify_signed_url` checks it against `APP_KEY` and `APP_PREVIOUS_KEYS` and returns `invalid` or `expired`. The URL a lane signs must be the one it later verifies, so give the disk an absolute `url` (the host is part of the signature, as in Laravel).

Demo: `/demo/rust-storage` uploads through the Rust lane, lists the file from PHP and from Rust, and opens signed links (valid, tampered, expired).
