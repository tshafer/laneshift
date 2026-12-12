# Shadow: two shadowed primaries (rust /api/v2, go /api/v3, each replayed to php by the proxy) and the php control.
pk shadow
check GET '/api/v2/products?q=mug'      rust 200 '"data"'
check GET '/api/v3/products?q=mug'      go   200 '"data"'
check GET '/lane/php/api/products?q=mug' php  200 '"data"'
