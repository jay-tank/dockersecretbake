use serde::{Deserialize, Serialize};

#[derive(Serialize, Deserialize)]
pub struct Invoice {
    pub id: u64,
    // Renamed on the wire to "amountCents", but the old wire name is kept
    // as an alias so old payloads still deserialize correctly.
    #[serde(rename = "amountCents", alias = "amount")]
    pub amount: u64,
}
