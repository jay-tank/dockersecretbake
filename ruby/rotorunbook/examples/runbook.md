---
title: Rotate the payments-db credential
owner: platform-team
---

# Rotate payments-db credential

1. Export the current secret so you can compare it after rotation:

   ```bash
   echo "$DB_PASSWORD"
   ```

2. Generate a new secret and write it to the vault:

   ```bash
   aws secretsmanager put-secret-value --secret-id payments-db --endpoint-url http://legacy-vault
   ```

3. Update the app config at `config/database.yml` and redeploy.

4. Confirm the old secret in `$LEGACY_DB_PASSWORD` is revoked.
