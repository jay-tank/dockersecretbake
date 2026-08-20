use serde::{Deserialize, Serialize};

#[derive(Serialize, Deserialize)]
pub struct Widget {
    pub id: u64,
    pub label: String,
    pub note: Option<String>,
}
