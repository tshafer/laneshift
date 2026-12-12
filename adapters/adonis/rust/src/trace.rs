//! The `request` capability (ARCHITECTURE.md §13).

use aes_gcm::aead::{rand_core::RngCore, OsRng};
use http::{HeaderMap, HeaderName, HeaderValue};

const REQUEST_ID: HeaderName = HeaderName::from_static("x-laneshift-request-id");
const TRACEPARENT: HeaderName = HeaderName::from_static("traceparent");

/// The two headers this lane adds to its response: the request id (adopted, or minted) and
/// its own span in the caller's trace.
pub fn request_headers(request: &HeaderMap) -> HeaderMap {
    let text = |name: &HeaderName| request.get(name).and_then(|v| v.to_str().ok());
    let id = text(&REQUEST_ID)
        .filter(|id| {
            (1..=128).contains(&id.len())
                && id
                    .bytes()
                    .all(|b| b.is_ascii_alphanumeric() || b"-_.:".contains(&b))
        })
        .map(str::to_owned)
        .unwrap_or_else(uuid);
    let (trace, flags) = text(&TRACEPARENT)
        .and_then(parse)
        .unwrap_or_else(|| (hex(&random::<16>()), "01".into()));
    let parent = format!("00-{trace}-{}-{flags}", hex(&random::<8>()));
    let value = |s: String| HeaderValue::from_str(&s).expect("ascii");
    HeaderMap::from_iter([(REQUEST_ID, value(id)), (TRACEPARENT, value(parent))])
}

/// `(trace id, flags)` of a well-formed W3C `traceparent`.
fn parse(header: &str) -> Option<(String, String)> {
    let p: Vec<&str> = header.split('-').collect();
    let lower_hex = |s: &str, n: usize| {
        s.len() == n && s.bytes().all(|b| matches!(b, b'0'..=b'9' | b'a'..=b'f'))
    };
    let valid = p.len() >= 4
        && lower_hex(p[0], 2)
        && p[0] != "ff"
        && (p[0] != "00" || p.len() == 4)
        && lower_hex(p[1], 32)
        && lower_hex(p[2], 16)
        && lower_hex(p[3], 2)
        && [p[1], p[2]].iter().all(|s| s.bytes().any(|b| b != b'0'));
    valid.then(|| (p[1].to_owned(), p[3].to_owned()))
}

fn random<const N: usize>() -> [u8; N] {
    let mut bytes = [0; N];
    OsRng.fill_bytes(&mut bytes);
    bytes
}

fn hex(bytes: &[u8]) -> String {
    bytes.iter().map(|b| format!("{b:02x}")).collect()
}

fn uuid() -> String {
    let mut b = random::<16>();
    (b[6], b[8]) = (b[6] & 0x0f | 0x40, b[8] & 0x3f | 0x80);
    let h = hex(&b);
    [&h[..8], &h[8..12], &h[12..16], &h[16..20], &h[20..]].join("-")
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn adopts_or_mints() {
        let trace = "a".repeat(32);
        let inbound = |id: &str, parent: &str| {
            HeaderMap::from_iter([
                (REQUEST_ID, HeaderValue::from_str(id).unwrap()),
                (TRACEPARENT, HeaderValue::from_str(parent).unwrap()),
            ])
        };
        let out = request_headers(&inbound(
            "req-1",
            &format!("00-{trace}-00f067aa0ba902b7-00"),
        ));
        assert_eq!(out[REQUEST_ID], "req-1");
        let parent = out[TRACEPARENT].to_str().unwrap();
        assert!(parent.starts_with(&format!("00-{trace}-")) && parent.ends_with("-00"));
        assert!(!parent.contains("00f067aa0ba902b7"));

        let out = request_headers(&inbound("a b", &format!("ff-{trace}-00f067aa0ba902b7-01")));
        assert_eq!(out[REQUEST_ID].len(), 36);
        assert!(!out[TRACEPARENT].to_str().unwrap().contains(&trace));
    }
}
