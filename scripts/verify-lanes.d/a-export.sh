# Export: the same CSV/JSON in every lane (fork A). /export/* keeps going to go through the route map.
pk export
for l in php rust go; do
  check GET "/lane/$l/export/products.csv"  $l 200 '^id,name,slug,price,stock,featured,tags,released'
  cp "$T/body" "$T/exp-$l.csv"
  check GET "/lane/$l/export/products.json" $l 200 '"products"'
done
check GET /export/products.csv go 200 '^id,name,slug'
PL=; cmp -s "$T/exp-php.csv" "$T/exp-rust.csv" && cmp -s "$T/exp-rust.csv" "$T/exp-go.csv" && ok "export: the three CSVs are byte-identical" || bad "export: the three CSVs differ (php/rust/go: $(wc -c <"$T/exp-php.csv") $(wc -c <"$T/exp-rust.csv") $(wc -c <"$T/exp-go.csv") bytes)"
