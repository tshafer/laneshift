//! Minimal PHP `serialize` / `unserialize` — enough for Laravel sessions, cache values and queued commands.
use crate::Error;

#[derive(Debug, Clone, PartialEq)]
pub enum Value {
    Null,
    Bool(bool),
    Int(i64),
    Float(f64),
    Str(Vec<u8>),
    Array(Vec<(Value, Value)>),
    /// Object props with `\0Class\0` / `\0*\0` visibility prefixes stripped.
    Object { class: String, props: Vec<(String, Value)> },
}

impl Value {
    pub fn str(s: &str) -> Value {
        Value::Str(s.as_bytes().to_vec())
    }
    pub fn as_str(&self) -> Option<&str> {
        match self {
            Value::Str(b) => std::str::from_utf8(b).ok(),
            _ => None,
        }
    }
    pub fn as_i64(&self) -> Option<i64> {
        match self {
            Value::Int(i) => Some(*i),
            Value::Str(_) => self.as_str()?.parse().ok(),
            _ => None,
        }
    }
    /// Look up an array key or object property by name.
    pub fn get(&self, key: &str) -> Option<&Value> {
        match self {
            Value::Array(kv) => kv.iter().find(|(k, _)| key_is(k, key)).map(|(_, v)| v),
            Value::Object { props, .. } => props.iter().find(|(k, _)| k == key).map(|(_, v)| v),
            _ => None,
        }
    }
    /// Lossy JSON view: sequential int-keyed arrays become JSON arrays, everything else objects.
    pub fn to_json(&self) -> serde_json::Value {
        use serde_json::Value as J;
        match self {
            Value::Null => J::Null,
            Value::Bool(b) => J::Bool(*b),
            Value::Int(i) => J::from(*i),
            Value::Float(f) => serde_json::Number::from_f64(*f).map(J::Number).unwrap_or(J::Null),
            Value::Str(b) => J::String(String::from_utf8_lossy(b).into_owned()),
            Value::Array(kv) => {
                if kv.iter().enumerate().all(|(i, (k, _))| matches!(k, Value::Int(n) if *n == i as i64)) {
                    J::Array(kv.iter().map(|(_, v)| v.to_json()).collect())
                } else {
                    J::Object(kv.iter().map(|(k, v)| (key_string(k), v.to_json())).collect())
                }
            }
            Value::Object { props, .. } => J::Object(props.iter().map(|(k, v)| (k.clone(), v.to_json())).collect()),
        }
    }
}

fn key_is(k: &Value, key: &str) -> bool {
    match k {
        Value::Str(b) => b == key.as_bytes(),
        Value::Int(i) => i.to_string() == key,
        _ => false,
    }
}
fn key_string(k: &Value) -> String {
    match k {
        Value::Str(b) => String::from_utf8_lossy(b).into_owned(),
        Value::Int(i) => i.to_string(),
        _ => String::new(),
    }
}

impl From<&serde_json::Value> for Value {
    fn from(j: &serde_json::Value) -> Value {
        use serde_json::Value as J;
        match j {
            J::Null => Value::Null,
            J::Bool(b) => Value::Bool(*b),
            J::Number(n) => n.as_i64().map(Value::Int).unwrap_or_else(|| Value::Float(n.as_f64().unwrap_or(0.0))),
            J::String(s) => Value::str(s),
            J::Array(a) => Value::Array(a.iter().enumerate().map(|(i, v)| (Value::Int(i as i64), v.into())).collect()),
            J::Object(o) => Value::Array(o.iter().map(|(k, v)| (Value::str(k), v.into())).collect()),
        }
    }
}

pub fn serialize(v: &Value) -> Vec<u8> {
    let mut o = Vec::new();
    ser(v, &mut o);
    o
}

fn ser(v: &Value, o: &mut Vec<u8>) {
    let w = |o: &mut Vec<u8>, s: String| o.extend_from_slice(s.as_bytes());
    match v {
        Value::Null => w(o, "N;".into()),
        Value::Bool(b) => w(o, format!("b:{};", *b as u8)),
        Value::Int(i) => w(o, format!("i:{i};")),
        Value::Float(f) if f.is_nan() => w(o, "d:NAN;".into()),
        Value::Float(f) if f.is_infinite() => w(o, format!("d:{}INF;", if *f < 0.0 { "-" } else { "" })),
        Value::Float(f) => w(o, format!("d:{f};")),
        Value::Str(b) => {
            w(o, format!("s:{}:\"", b.len()));
            o.extend_from_slice(b);
            o.extend_from_slice(b"\";");
        }
        Value::Array(kv) => {
            w(o, format!("a:{}:{{", kv.len()));
            for (k, v) in kv {
                ser(k, o);
                ser(v, o);
            }
            o.push(b'}');
        }
        Value::Object { class, props } => {
            w(o, format!("O:{}:\"{}\":{}:{{", class.len(), class, props.len()));
            for (k, v) in props {
                ser(&Value::str(k), o);
                ser(v, o);
            }
            o.push(b'}');
        }
    }
}

pub fn unserialize(data: &[u8]) -> Result<Value, Error> {
    let mut p = P { d: data, i: 0 };
    p.value()
}

struct P<'a> {
    d: &'a [u8],
    i: usize,
}

impl P<'_> {
    fn err<T>(&self, m: &str) -> Result<T, Error> {
        Err(Error::Php(format!("{m} at byte {}", self.i)))
    }
    fn expect(&mut self, c: u8) -> Result<(), Error> {
        if self.d.get(self.i) == Some(&c) {
            self.i += 1;
            Ok(())
        } else {
            self.err(&format!("expected '{}'", c as char))
        }
    }
    /// Read bytes up to (and consume) `end`.
    fn until(&mut self, end: u8) -> Result<&str, Error> {
        let s = self.i;
        while self.d.get(self.i).is_some_and(|&c| c != end) {
            self.i += 1;
        }
        let r = std::str::from_utf8(&self.d[s..self.i]).or_else(|_| self.err("bad utf8"))?;
        self.expect(end)?;
        Ok(r)
    }
    fn len_str(&mut self) -> Result<Vec<u8>, Error> {
        let n: usize = self.until(b':')?.parse().or_else(|_| self.err("bad length"))?;
        self.expect(b'"')?;
        let end = self.i + n;
        if end > self.d.len() {
            return self.err("string past end");
        }
        let s = self.d[self.i..end].to_vec();
        self.i = end;
        self.expect(b'"')?;
        Ok(s)
    }
    fn value(&mut self) -> Result<Value, Error> {
        let t = *self.d.get(self.i).ok_or_else(|| Error::Php("unexpected end".into()))?;
        self.i += 1;
        if t == b'N' {
            self.expect(b';')?;
            return Ok(Value::Null);
        }
        self.expect(b':')?;
        match t {
            b'b' => Ok(Value::Bool(self.until(b';')? == "1")),
            b'i' => Ok(Value::Int(self.until(b';')?.parse().or_else(|_| self.err("bad int"))?)),
            b'd' => Ok(Value::Float(match self.until(b';')? {
                "NAN" => f64::NAN,
                "INF" => f64::INFINITY,
                "-INF" => f64::NEG_INFINITY,
                s => s.parse().or_else(|_| self.err("bad float"))?,
            })),
            b's' => {
                let s = self.len_str()?;
                self.expect(b';')?;
                Ok(Value::Str(s))
            }
            b'a' => {
                let n: usize = self.until(b':')?.parse().or_else(|_| self.err("bad count"))?;
                self.expect(b'{')?;
                let mut kv = Vec::with_capacity(n.min(1024));
                for _ in 0..n {
                    let k = self.value()?;
                    kv.push((k, self.value()?));
                }
                self.expect(b'}')?;
                Ok(Value::Array(kv))
            }
            b'O' => {
                let class = String::from_utf8_lossy(&self.len_str()?).into_owned();
                self.expect(b':')?;
                let n: usize = self.until(b':')?.parse().or_else(|_| self.err("bad count"))?;
                self.expect(b'{')?;
                let mut props = Vec::with_capacity(n.min(1024));
                for _ in 0..n {
                    let k = self.value()?;
                    let name = key_string(&k);
                    let name = name.rsplit('\0').next().unwrap_or("").to_string();
                    props.push((name, self.value()?));
                }
                self.expect(b'}')?;
                Ok(Value::Object { class, props })
            }
            _ => self.err("unsupported type"),
        }
    }
}
