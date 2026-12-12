# rust-hello

Smallest possible Rust lane. From your Laravel root:

```sh
LARAVEL_ROOT=. cargo run --manifest-path examples/rust-hello/Cargo.toml
curl localhost:7001/__laneshift/health      # {"ok":true,"lane":"rust"}
curl localhost:7001/rust/hello              # user_id comes from the Laravel session cookie
```
