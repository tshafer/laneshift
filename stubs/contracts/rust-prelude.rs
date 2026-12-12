use axum::{
    body::Bytes,
    extract::{Query, RawPathParams},
    http::{header, StatusCode},
    response::{IntoResponse, Response},
    routing::{delete, get, patch, post, put},
    Router,
};
use laneshift::validation::{ValidationErrors, Validator};
use serde::{de::DeserializeOwned, Deserialize, Serialize};
use serde_json::{json, Map, Value};
use std::{future::Future, sync::Arc};

/// Where a request field travels: 0 = path, 1 = query, 2 = JSON body.
/// `kind` is the declared scalar type (`int`, `float`, `bool`, `string`) used to coerce path and query strings.
pub struct Field {
    pub name: &'static str,
    pub loc: u8,
    pub kind: &'static str,
}

/// Everything the runtime needs to know about one operation.
pub struct Spec {
    pub id: &'static str,
    pub status: u16,
    pub fields: &'static [Field],
    /// (field path, §26 rule string) in reporting order.
    pub rules: &'static [(&'static str, &'static str)],
    /// (field, JSON value) applied when the field is absent.
    pub defaults: &'static [(&'static str, &'static str)],
}

/// What a handler's error enum turns into.
pub enum Failure {
    Mapped { status: u16, code: &'static str, message: &'static str },
    Validation(ValidationErrors),
    Internal(String),
}

fn json_response(status: u16, body: Value) -> Response {
    let mut r = (StatusCode::from_u16(status).unwrap_or(StatusCode::INTERNAL_SERVER_ERROR), body.to_string()).into_response();
    r.headers_mut().insert(header::CONTENT_TYPE, header::HeaderValue::from_static("application/json"));
    r
}

fn coerce(kind: &str, s: &str) -> Value {
    match kind {
        "int" => s.parse::<i64>().map(Value::from).unwrap_or_else(|_| Value::from(s)),
        "float" => s.parse::<f64>().ok().filter(|f| f.is_finite()).map(Value::from).unwrap_or_else(|| Value::from(s)),
        "bool" => match s {
            "true" | "1" => Value::Bool(true),
            "false" | "0" => Value::Bool(false),
            _ => Value::from(s),
        },
        _ => Value::from(s),
    }
}

/// Path + query + JSON body merged into one object; path and query scalars coerced by declared type; defaults filled.
pub fn build_input(spec: &Spec, path: &[(String, String)], query: &[(String, String)], body: &[u8]) -> Value {
    let body: Value = serde_json::from_slice(body).unwrap_or(Value::Null);
    let mut out = Map::new();
    for f in spec.fields {
        let raw: Option<Value> = match f.loc {
            0 => path.iter().find(|(k, _)| k == f.name).map(|(_, v)| coerce(f.kind, v)),
            1 => query.iter().find(|(k, _)| k == f.name).filter(|(_, v)| !v.is_empty()).map(|(_, v)| coerce(f.kind, v)),
            _ => body.get(f.name).cloned(),
        };
        match raw {
            Some(Value::Null) | None => match spec.defaults.iter().find(|(k, _)| *k == f.name) {
                Some((_, d)) => {
                    out.insert(f.name.into(), serde_json::from_str(d).unwrap_or(Value::Null));
                }
                None if f.loc == 2 && body.get(f.name).is_some() => {
                    out.insert(f.name.into(), Value::Null);
                }
                None => {}
            },
            Some(v) => {
                out.insert(f.name.into(), v);
            }
        }
    }
    Value::Object(out)
}

/// `:field` placeholders filled from the request input; unknown ones stay as written.
fn fill(template: &str, input: &Value) -> String {
    let mut out = String::new();
    let b = template.as_bytes();
    let mut i = 0;
    while i < b.len() {
        if b[i] == b':' {
            let mut j = i + 1;
            while j < b.len() && (b[j].is_ascii_alphanumeric() || b[j] == b'_') {
                j += 1;
            }
            let key = &template[i + 1..j];
            let val = match input.get(key) {
                Some(Value::String(s)) if j > i + 1 => Some(s.clone()),
                Some(Value::Number(n)) if j > i + 1 => Some(n.to_string()),
                Some(Value::Bool(t)) if j > i + 1 => Some(if *t { "1".into() } else { String::new() }),
                _ => None,
            };
            match val {
                Some(v) => out.push_str(&v),
                None => out.push_str(&template[i..j]),
            }
            i = j;
        } else {
            let ch = template[i..].chars().next().unwrap();
            out.push(ch);
            i += ch.len_utf8();
        }
    }
    out
}

fn failure_response(f: Failure, input: &Value) -> Response {
    match f {
        Failure::Mapped { status, code, message } => json_response(status, json!({"message": fill(message, input), "code": code})),
        Failure::Validation(e) => json_response(422, e.to_json()),
        Failure::Internal(e) => {
            eprintln!("contract handler error: {e}");
            json_response(500, json!({"message": "Server Error"}))
        }
    }
}

/// The whole request cycle of one operation: build input, validate (§26), decode, call the handler, encode.
pub async fn serve<Req, Res, Fut>(spec: &'static Spec, path: RawPathParams, query: Vec<(String, String)>, body: Bytes, call: impl FnOnce(Req) -> Fut + Send) -> Response
where
    Req: DeserializeOwned + Send,
    Res: Serialize,
    Fut: Future<Output = Result<Res, Failure>> + Send,
{
    let path: Vec<(String, String)> = path.iter().map(|(k, v)| (k.to_string(), v.to_string())).collect();
    let input = build_input(spec, &path, &query, &body);
    let validated = match Validator::make(input.clone(), spec.rules.iter().copied()).validate().await {
        Ok(v) => v.0,
        Err(e) => return json_response(422, e.to_json()),
    };
    let req: Req = match serde_json::from_value(validated) {
        Ok(r) => r,
        Err(e) => return failure_response(Failure::Internal(format!("{}: cannot decode validated input: {e}", spec.id)), &input),
    };
    match call(req).await {
        Ok(res) => match serde_json::to_value(&res) {
            Ok(v) => json_response(spec.status, v),
            Err(e) => failure_response(Failure::Internal(e.to_string()), &input),
        },
        Err(f) => failure_response(f, &input),
    }
}
