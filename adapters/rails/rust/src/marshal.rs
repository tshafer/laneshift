//! The subset of Ruby's Marshal 4.8 that plain session and cache data uses.
//! Anything carrying a Ruby class is rejected rather than guessed at.
use crate::{Error, Result, Value};
use serde_json::{Map, Number};

fn bad(msg: &str) -> Error {
    Error::Format(format!("Marshal: {msg}"))
}

struct Loader<'a> {
    b: &'a [u8],
    symbols: Vec<String>,
    /// `None` while the object is still being built (a back-reference to it is a cycle).
    objects: Vec<Option<Value>>,
    depth: u8,
    /// Back-references copy; this caps the total copied.
    budget: usize,
}

impl<'a> Loader<'a> {
    fn take(&mut self, n: usize) -> Result<&'a [u8]> {
        if n > self.b.len() {
            return Err(bad("truncated"));
        }
        let (head, tail) = self.b.split_at(n);
        self.b = tail;
        Ok(head)
    }
    fn byte(&mut self) -> Result<u8> {
        Ok(self.take(1)?[0])
    }
    fn long(&mut self) -> Result<i64> {
        let c = self.byte()? as i8 as i64;
        Ok(match c {
            0 => 0,
            5.. => c - 5,
            ..=-5 => c + 5,
            1..=4 => self.take(c as usize)?.iter().rev().fold(0, |x, &b| (x << 8) | b as i64),
            _ => self.take(-c as usize)?.iter().enumerate().fold(-1i64, |x, (i, &b)| (x & !(0xff << (8 * i))) | ((b as i64) << (8 * i))),
        })
    }
    /// A length, bounded by the bytes left so bad input cannot force a huge allocation.
    fn len(&mut self) -> Result<usize> {
        let n = self.long()?;
        usize::try_from(n).ok().filter(|n| *n <= self.b.len()).ok_or_else(|| bad("bad length"))
    }
    fn string(&mut self) -> Result<String> {
        let n = self.len()?;
        String::from_utf8(self.take(n)?.to_vec()).map_err(|_| bad("binary string"))
    }
    fn slot(&mut self) -> usize {
        self.objects.push(None);
        self.objects.len() - 1
    }

    fn value(&mut self) -> Result<Value> {
        if self.depth == 64 {
            return Err(bad("too deep"));
        }
        self.depth += 1;
        let v = self.node();
        self.depth -= 1;
        v
    }

    fn node(&mut self) -> Result<Value> {
        self.budget = self.budget.checked_sub(1).ok_or_else(|| bad("too large"))?;
        Ok(match self.byte()? {
            b'0' => Value::Null,
            b'T' => Value::Bool(true),
            b'F' => Value::Bool(false),
            b'i' => Value::from(self.long()?),
            b':' => {
                let s = self.string()?;
                self.symbols.push(s.clone());
                Value::String(s)
            }
            b';' => {
                let i = self.long()? as usize;
                Value::String(self.symbols.get(i).ok_or_else(|| bad("bad symbol link"))?.clone())
            }
            b'@' => {
                let i = self.long()? as usize;
                let v = self.objects.get(i).and_then(Option::clone).ok_or_else(|| bad("bad object link"))?;
                self.budget = self.budget.checked_sub(weight(&v)).ok_or_else(|| bad("too large"))?;
                v
            }
            // value with instance variables: only string/symbol encodings
            b'I' => {
                let v = self.value()?;
                for _ in 0..self.len()? {
                    let name = self.value()?;
                    self.value()?;
                    if name != "E" && name != "encoding" {
                        return Err(bad("unsupported instance variable"));
                    }
                }
                v
            }
            b'"' => {
                let i = self.slot();
                let v = Value::String(self.string()?);
                self.objects[i] = Some(v.clone());
                v
            }
            b'f' => {
                let i = self.slot();
                let f: f64 = self.string()?.parse().map_err(|_| bad("bad float"))?;
                let v = Number::from_f64(f).map_or(Value::Null, Value::Number);
                self.objects[i] = Some(v.clone());
                v
            }
            b'l' => {
                let i = self.slot();
                let negative = self.byte()? == b'-';
                let n = self.len()? * 2;
                let digits = self.take(n)?;
                if digits.iter().skip(8).any(|&d| d != 0) {
                    return Err(bad("integer beyond 64 bits"));
                }
                let mag = digits.iter().take(8).rev().fold(0u64, |x, &b| (x << 8) | b as u64);
                let x = if negative { -(mag as i128) } else { mag as i128 };
                let v = Value::from(i64::try_from(x).map_err(|_| bad("integer beyond 64 bits"))?);
                self.objects[i] = Some(v.clone());
                v
            }
            b'[' => {
                let i = self.slot();
                let n = self.len()?;
                let v = Value::Array((0..n).map(|_| self.value()).collect::<Result<_>>()?);
                self.objects[i] = Some(v.clone());
                v
            }
            b'{' => {
                let i = self.slot();
                let mut m = Map::new();
                for _ in 0..self.len()? {
                    let k = match self.value()? {
                        Value::String(s) => s,
                        Value::Number(n) => n.to_string(),
                        _ => return Err(bad("unsupported hash key")),
                    };
                    m.insert(k, self.value()?);
                }
                let v = Value::Object(m);
                self.objects[i] = Some(v.clone());
                v
            }
            t => return Err(bad(&format!("unsupported type {:?} (a custom Ruby class?)", t as char))),
        })
    }
}

fn weight(v: &Value) -> usize {
    match v {
        Value::Array(a) => 1 + a.iter().map(weight).sum::<usize>(),
        Value::Object(m) => 1 + m.values().map(weight).sum::<usize>(),
        Value::String(s) => 1 + s.len() / 64,
        _ => 1,
    }
}

pub fn load(data: &[u8]) -> Result<Value> {
    let b = data.strip_prefix(&[4, 8]).ok_or_else(|| bad("not Marshal 4.8"))?;
    Loader { b, symbols: Vec::new(), objects: Vec::new(), depth: 0, budget: 1_000_000 }.value()
}

/// Object keys become Ruby Strings.
pub fn dump(v: &Value) -> Result<Vec<u8>> {
    let mut d = Dumper { b: vec![4, 8], e: false };
    d.value(v)?;
    Ok(d.b)
}

struct Dumper {
    b: Vec<u8>,
    /// The `:E` symbol has been written.
    e: bool,
}

impl Dumper {
    fn long(&mut self, mut x: i64) {
        match x {
            0 => self.b.push(0),
            1..=122 => self.b.push((x + 5) as u8),
            -123..=-1 => self.b.push((x - 5) as u8),
            _ => {
                let mut buf = Vec::new();
                for i in 1..=4i8 {
                    buf.push(x as u8);
                    x >>= 8;
                    if x == 0 || x == -1 {
                        self.b.push(if x == 0 { i as u8 } else { (-i) as u8 });
                        self.b.extend(buf);
                        return;
                    }
                }
            }
        }
    }
    fn raw(&mut self, s: &str) {
        self.long(s.len() as i64);
        self.b.extend_from_slice(s.as_bytes());
    }
    fn string(&mut self, s: &str) {
        self.b.extend_from_slice(b"I\"");
        self.raw(s);
        self.long(1);
        if self.e {
            self.b.extend_from_slice(&[b';', 0]);
        } else {
            self.b.push(b':');
            self.raw("E");
            self.e = true;
        }
        self.b.push(b'T');
    }
    fn value(&mut self, v: &Value) -> Result<()> {
        match v {
            Value::Null => self.b.push(b'0'),
            Value::Bool(x) => self.b.push(if *x { b'T' } else { b'F' }),
            Value::String(s) => self.string(s),
            Value::Number(n) => match n.as_i64() {
                // Ruby's Marshal fixnum range
                Some(x) if (-(1 << 30)..1 << 30).contains(&x) => {
                    self.b.push(b'i');
                    self.long(x);
                }
                _ if n.is_f64() => {
                    self.b.push(b'f');
                    self.raw(&n.to_string());
                }
                _ => {
                    let (sign, mut mag) = match n.as_i64() {
                        Some(x) if x < 0 => (b'-', x.unsigned_abs()),
                        _ => (b'+', n.as_u64().ok_or_else(|| bad("bad number"))?),
                    };
                    let mut le = Vec::new();
                    while mag > 0 {
                        le.push(mag as u8);
                        mag >>= 8;
                    }
                    if le.len() % 2 == 1 {
                        le.push(0);
                    }
                    self.b.extend_from_slice(&[b'l', sign]);
                    self.long(le.len() as i64 / 2);
                    self.b.extend(le);
                }
            },
            Value::Array(a) => {
                self.b.push(b'[');
                self.long(a.len() as i64);
                a.iter().try_for_each(|x| self.value(x))?;
            }
            Value::Object(m) => {
                self.b.push(b'{');
                self.long(m.len() as i64);
                for (k, x) in m {
                    self.string(k);
                    self.value(x)?;
                }
            }
        }
        Ok(())
    }
}
