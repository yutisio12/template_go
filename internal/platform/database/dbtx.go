package database

import db "github.com/agung/template-go/internal/generated/db"

// DBTX adalah interface minimal yang dipenuhi baik *pgxpool.Pool maupun pgx.Tx.
// Repository menerima interface ini supaya bisa dipakai di dalam transaksi.
type DBTX = db.DBTX
