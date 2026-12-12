//! /lane/rust/export/products.{csv,json}: the same export the Go lane serves, columns and rows identical.
use crate::{api, fail, models::Product, reply, AppState, COLS};
use axum::{extract::State, http::{header, HeaderValue}, response::{IntoResponse, Response}};
use serde_json::json;

async fn rows(s: &AppState) -> Result<Vec<Product>, sqlx::Error> {
    sqlx::query_as::<_, Product>(&format!("SELECT {COLS} FROM products ORDER BY id")).fetch_all(&s.pool).await
}

fn cell(v: &str) -> String {
    if v.contains([',', '"', '\n', '\r']) { format!("\"{}\"", v.replace('"', "\"\"")) } else { v.to_string() }
}

pub async fn csv(State(s): State<AppState>) -> Response {
    let ps = match rows(&s).await { Ok(p) => p, Err(e) => return fail(e) };
    let mut out = String::from("id,name,slug,price,stock,featured,tags,released\n");
    for p in &ps {
        let tags = p.tags.as_array().map(|a| a.iter().filter_map(|t| t.as_str()).collect::<Vec<_>>().join("|")).unwrap_or_default();
        let line = [p.id.to_string(), cell(&p.name), cell(&p.slug), p.price.clone(), p.stock.to_string(), p.featured.to_string(), cell(&tags), p.released_at.format("%Y-%m-%d").to_string()];
        out.push_str(&line.join(","));
        out.push('\n');
    }
    let mut r = out.into_response();
    let h = r.headers_mut();
    h.insert(header::CONTENT_TYPE, HeaderValue::from_static("text/csv; charset=utf-8"));
    h.insert(header::CONTENT_DISPOSITION, HeaderValue::from_static("attachment; filename=\"products.csv\""));
    h.insert("x-served-by", HeaderValue::from_static("rust"));
    r
}

pub async fn json(State(s): State<AppState>) -> Response {
    match rows(&s).await {
        Ok(ps) => reply(200, json!({"lane": "rust", "count": ps.len(), "products": ps.iter().map(api).collect::<Vec<_>>()})),
        Err(e) => fail(e),
    }
}
