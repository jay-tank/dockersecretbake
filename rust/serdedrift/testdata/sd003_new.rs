use serde::{Deserialize, Serialize};

#[derive(Serialize, Deserialize)]
pub struct Account {
    pub id: u64,
    // The `acct_name` alias was dropped during a "cleanup".
    pub name: String,
}
