package main

import "testing"

func fkFor(t *testing.T, fks []ForeignKey, table, col string) ForeignKey {
	t.Helper()
	for _, fk := range fks {
		if fk.Table == table && fk.Column == col {
			return fk
		}
	}
	t.Fatalf("expected FK %s.%s not found in %+v", table, col, fks)
	return ForeignKey{}
}

func TestScanCreateTableInlineFK(t *testing.T) {
	sql := `CREATE TABLE orders (
		id BIGSERIAL PRIMARY KEY,
		user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE
	);`
	fks, idxs, err := scanText(sql, "test.sql")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	fk := fkFor(t, fks, "orders", "user_id")
	if fk.ReferencedTbl != "users" {
		t.Errorf("expected referenced table users, got %s", fk.ReferencedTbl)
	}

	foundPK := false
	for _, ix := range idxs {
		if ix.Table == "orders" && ix.Kind == "primary_key" && len(ix.Columns) == 1 && ix.Columns[0] == "id" {
			foundPK = true
		}
	}
	if !foundPK {
		t.Errorf("expected primary key index on orders.id, got %+v", idxs)
	}
}

func TestScanCreateTableTableLevelFK(t *testing.T) {
	sql := `CREATE TABLE orders (
		id BIGSERIAL PRIMARY KEY,
		user_id BIGINT NOT NULL,
		CONSTRAINT fk_orders_user FOREIGN KEY (user_id) REFERENCES users(id)
	);`
	fks, _, err := scanText(sql, "test.sql")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	fkFor(t, fks, "orders", "user_id")
}

func TestScanAlterTableAddColumnInlineFK(t *testing.T) {
	sql := `ALTER TABLE orders ADD COLUMN customer_id BIGINT REFERENCES customers(id);`
	fks, _, err := scanText(sql, "test.sql")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	fk := fkFor(t, fks, "orders", "customer_id")
	if fk.ReferencedTbl != "customers" {
		t.Errorf("expected customers, got %s", fk.ReferencedTbl)
	}
}

func TestScanAlterTableAddConstraintFK(t *testing.T) {
	sql := `ALTER TABLE orders ADD CONSTRAINT fk_orders_customer FOREIGN KEY (customer_id) REFERENCES customers(id);`
	fks, _, err := scanText(sql, "test.sql")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	fkFor(t, fks, "orders", "customer_id")
}

func TestScanCreateIndexSingleColumn(t *testing.T) {
	sql := `CREATE INDEX idx_orders_user_id ON orders (user_id);`
	_, idxs, err := scanText(sql, "test.sql")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(idxs) != 1 || idxs[0].Table != "orders" || len(idxs[0].Columns) != 1 || idxs[0].Columns[0] != "user_id" {
		t.Fatalf("unexpected index result: %+v", idxs)
	}
}

func TestScanCreateIndexConcurrentlyMultiColumn(t *testing.T) {
	sql := `CREATE INDEX CONCURRENTLY idx_line_items ON line_items (order_id, user_id);`
	_, idxs, err := scanText(sql, "test.sql")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(idxs) != 1 || len(idxs[0].Columns) != 2 || idxs[0].Columns[0] != "order_id" || idxs[0].Columns[1] != "user_id" {
		t.Fatalf("unexpected index result: %+v", idxs)
	}
}

func TestScanUniqueConstraintInline(t *testing.T) {
	sql := `CREATE TABLE profiles (
		id BIGSERIAL PRIMARY KEY,
		user_id BIGINT NOT NULL UNIQUE REFERENCES users(id)
	);`
	fks, idxs, err := scanText(sql, "test.sql")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	fkFor(t, fks, "profiles", "user_id")
	foundUnique := false
	for _, ix := range idxs {
		if ix.Table == "profiles" && ix.Kind == "unique" && len(ix.Columns) == 1 && ix.Columns[0] == "user_id" {
			foundUnique = true
		}
	}
	if !foundUnique {
		t.Errorf("expected unique index on profiles.user_id, got %+v", idxs)
	}
}

func TestSplitStatementsIgnoresSemicolonInString(t *testing.T) {
	sql := `CREATE TABLE t (id BIGINT, note TEXT DEFAULT 'a;b');
CREATE TABLE u (id BIGINT);`
	stmts := splitStatements(sql)
	if len(stmts) != 2 {
		t.Fatalf("expected 2 statements, got %d: %+v", len(stmts), stmts)
	}
}

func TestFindSQLFilesSortsByName(t *testing.T) {
	files, err := findSQLFiles("testdata/di001")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(files) != 2 {
		t.Fatalf("expected 2 files, got %v", files)
	}
	if files[0] > files[1] {
		t.Errorf("expected sorted order, got %v", files)
	}
}
