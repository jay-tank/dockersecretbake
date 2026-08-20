use serde::{Deserialize, Serialize};

#[derive(Serialize, Deserialize)]
pub struct User {
    pub id: u64,
    #[serde(rename = "emailAddress")]
    pub email: String,
}
