use serde::{Deserialize, Serialize};

#[derive(Serialize, Deserialize)]
pub struct Widget {
    pub id: u64,
    pub label: String,
    pub note: Option<String>,
    // A new optional field was added — non-breaking for old payloads.
    pub tags: Option<Vec<String>>,
}

#[derive(Serialize, Deserialize)]
pub struct Unrelated {
    pub value: i32,
}
