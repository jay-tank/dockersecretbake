use serde::{Deserialize, Serialize};

#[derive(Serialize, Deserialize)]
pub struct Order {
    pub id: u64,
    pub customer_id: u64,
    // `total_cents` was removed entirely with no replacement.
}
