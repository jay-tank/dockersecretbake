use serde::{Deserialize, Serialize};

#[derive(Serialize, Deserialize)]
pub struct Account {
    pub id: u64,
    pub email: String,
    #[serde(alias = "acct_name")]
    pub name: String,
    pub balance_cents: u64,
}
