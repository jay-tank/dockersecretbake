use serde::{Deserialize, Serialize};

#[derive(Serialize, Deserialize)]
pub struct Account {
    pub id: u64,
    #[serde(alias = "acct_name")]
    pub name: String,
}
