//! Rust implementation of the billing contracts (ARCHITECTURE §31B). Types, validation and routing come from the
//! generated `contracts.rs`; this file is only the business logic, identical to demo/app/Contracts/Billing/Handlers.php.
use crate::contracts::*;
use axum::Router;
use serde_json::Value;
use std::sync::{Arc, Mutex};

struct Row {
    id: i64,
    number: String,
    customer: String,
    status: InvoiceStatus,
    note: Option<String>,
    issued_on: String,
    lines: Vec<LineItem>,
}

impl Row {
    fn total(&self) -> i64 {
        self.lines.iter().map(|l| l.qty * l.unit_cents).sum()
    }
}

pub struct Handler {
    rows: Mutex<Vec<Row>>,
}

impl Handler {
    pub fn new() -> Self {
        let seed: Vec<Value> = serde_json::from_str(include_str!("../../../contracts/seed.json")).expect("contracts/seed.json");
        let rows = seed
            .iter()
            .map(|r| Row {
                id: r["id"].as_i64().unwrap(),
                number: r["number"].as_str().unwrap().into(),
                customer: r["customer"].as_str().unwrap().into(),
                status: serde_json::from_value(r["status"].clone()).unwrap(),
                note: r["note"].as_str().map(String::from),
                issued_on: r["issued_on"].as_str().unwrap().into(),
                lines: serde_json::from_value(r["lines"].clone()).unwrap(),
            })
            .collect();
        Self { rows: Mutex::new(rows) }
    }
}

impl FindInvoice for Handler {
    async fn handle(&self, req: FindInvoiceRequest) -> Result<FindInvoiceResponse, FindInvoiceError> {
        let rows = self.rows.lock().unwrap();
        let r = rows.iter().find(|r| r.id == req.id).ok_or(FindInvoiceError::InvoiceNotFound)?;
        Ok(FindInvoiceResponse {
            id: r.id,
            number: r.number.clone(),
            customer: r.customer.clone(),
            status: r.status,
            total_cents: r.total(),
            note: r.note.clone(),
            issued_on: r.issued_on.clone(),
            lines: r.lines.clone(),
        })
    }
}

impl ListInvoices for Handler {
    async fn handle(&self, req: ListInvoicesRequest) -> Result<ListInvoicesResponse, ListInvoicesError> {
        let rows = self.rows.lock().unwrap();
        let hits: Vec<&Row> = rows.iter().filter(|r| req.status.is_none_or(|s| r.status == s)).collect();
        let total = hits.len() as i64;
        let data = hits
            .iter()
            .skip(((req.page - 1) * req.per_page) as usize)
            .take(req.per_page as usize)
            .map(|r| InvoiceSummary { id: r.id, number: r.number.clone(), customer: r.customer.clone(), status: r.status, total_cents: r.total() })
            .collect();
        Ok(ListInvoicesResponse {
            data,
            meta: PageMeta { current_page: req.page, per_page: req.per_page, total, last_page: ((total + req.per_page - 1) / req.per_page).max(1) },
        })
    }
}

impl CreateInvoice for Handler {
    async fn handle(&self, req: CreateInvoiceRequest) -> Result<CreateInvoiceResponse, CreateInvoiceError> {
        // not persisted: PHP's per-request process could not share the row, and the three lanes must answer alike
        let rows = self.rows.lock().unwrap();
        if rows.iter().any(|r| r.customer == req.customer && r.status == InvoiceStatus::Open) {
            return Err(CreateInvoiceError::InvoiceDuplicate);
        }
        let id = rows.iter().map(|r| r.id).max().unwrap_or(0) + 1;
        let row = Row {
            id,
            number: format!("INV-{id:04}"),
            customer: req.customer,
            status: InvoiceStatus::Draft,
            note: req.note,
            issued_on: "2026-06-01".into(),
            lines: req.lines.into_iter().map(|l| LineItem { sku: l.sku, qty: l.qty, unit_cents: l.unit_cents }).collect(),
        };
        let out = CreateInvoiceResponse { id, number: row.number.clone(), status: row.status, total_cents: row.total() };
        Ok(out)
    }
}

/// All three billing operations on one router (merge before `.with_state`).
pub fn router<S: Clone + Send + Sync + 'static>() -> Router<S> {
    let h = Arc::new(Handler::new());
    let r = register_find_invoice(Router::new(), h.clone());
    let r = register_list_invoices(r, h.clone());
    register_create_invoice(r, h)
}

#[cfg(test)]
mod tests {
    use super::*;
    use axum::{body::Body, http::Request};
    use tower::ServiceExt;

    async fn call(method: &str, uri: &str, body: Option<&str>) -> (u16, Value) {
        let mut b = Request::builder().method(method).uri(uri);
        if body.is_some() {
            b = b.header("content-type", "application/json");
        }
        let res = router::<()>().oneshot(b.body(Body::from(body.unwrap_or("").to_string())).unwrap()).await.unwrap();
        let status = res.status().as_u16();
        let bytes = axum::body::to_bytes(res.into_body(), usize::MAX).await.unwrap();
        (status, serde_json::from_slice(&bytes).unwrap_or(Value::Null))
    }

    #[tokio::test]
    async fn find_ok_and_not_found() {
        let (s, b) = call("GET", "/api/billing/invoices/1", None).await;
        assert_eq!(s, 200);
        assert_eq!(b["number"], "INV-0001");
        assert_eq!(b["total_cents"], 7999);
        assert_eq!(b["note"], Value::Null);
        assert_eq!(b["lines"].as_array().unwrap().len(), 2);
        let (s, b) = call("GET", "/api/billing/invoices/99", None).await;
        assert_eq!((s, b), (404, serde_json::json!({"message": "Invoice 99 was not found.", "code": "invoice.not_found"})));
        let (s, b) = call("GET", "/api/billing/invoices/abc", None).await;
        assert_eq!(s, 422);
        assert_eq!(b["errors"]["id"][0], "The id field must be an integer.");
    }

    #[tokio::test]
    async fn list_paginates_and_filters() {
        let (s, b) = call("GET", "/api/billing/invoices?per_page=3&page=2", None).await;
        assert_eq!(s, 200);
        assert_eq!(b["data"].as_array().unwrap().len(), 3);
        assert_eq!(b["data"][0]["id"], 4);
        assert_eq!(b["meta"], serde_json::json!({"current_page": 2, "per_page": 3, "total": 7, "last_page": 3}));
        let (_, b) = call("GET", "/api/billing/invoices?status=open", None).await;
        assert_eq!(b["meta"]["total"], 3);
        let (s, _) = call("GET", "/api/billing/invoices?status=nope", None).await;
        assert_eq!(s, 422);
    }

    #[tokio::test]
    async fn create_201_422_409() {
        let ok = r#"{"customer":"Newco","lines":[{"sku":"SKU-100","qty":2,"unit_cents":500}]}"#;
        let (s, b) = call("POST", "/api/billing/invoices", Some(ok)).await;
        assert_eq!((s, b["total_cents"].as_i64(), b["status"].as_str()), (201, Some(1000), Some("draft")));
        let (s, b) = call("POST", "/api/billing/invoices", Some(r#"{"customer":"x","lines":[]}"#)).await;
        assert_eq!(s, 422);
        assert!(b["errors"]["customer"].is_array() && b["errors"]["lines"].is_array());
        assert!(b["message"].as_str().unwrap().contains("more error"));
        let dup = r#"{"customer":"Duplicate Co","lines":[{"sku":"SKU-100","qty":1,"unit_cents":1}]}"#;
        let (s, b) = call("POST", "/api/billing/invoices", Some(dup)).await;
        assert_eq!((s, b["code"].as_str()), (409, Some("invoice.duplicate")));
        assert_eq!(b["message"], "An open invoice for Duplicate Co already exists.");
    }
}
