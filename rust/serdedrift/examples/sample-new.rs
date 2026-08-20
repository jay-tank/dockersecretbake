use serde::{Deserialize, Serialize};

#[derive(Serialize, Deserialize)]
pub struct Account {
    pub id: u64,
    // Renamed on the wire, no alias kept for the old name (SD002).
    #[serde(rename = "emailAddress")]
    pub email: String,
    // The `acct_name` alias was dropped (SD003).
    pub name: String,
    // `balance_cents` was removed entirely with no replacement (SD001).
}
