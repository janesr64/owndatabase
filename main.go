package main

import (
	"fmt"
	"os"
	"owndatabase/internal/db"
	"path/filepath"
)

var dir string

func main() {
	dir = filepath.Join(os.TempDir(), "owndatabase_demo")
	err := os.RemoveAll(dir)
	if err != nil {
		return
	}
	err = os.MkdirAll(dir, 0755)
	if err != nil {
		return
	}

	fmt.Println("=== KV LAYER ===")
	demoKV()

	fmt.Println("\n=== TABLE CRUD ===")
	demoTable()

	fmt.Println("\n=== MULTIPLE INDICES ===")
	demoIndices()

	fmt.Println("\n=== ITERATION ===")
	demoIter()

	fmt.Println("\n=== TRANSACTIONS ===")
	demoTX()

	fmt.Println("\n=== SQL ===")
	demoSQL()

	fmt.Println("\n=== COMPACTION ===")
	demoCompact()

	fmt.Println("\n\nAll features demonstrated successfully.")
	err = os.RemoveAll(dir)
	if err != nil {
		return
	}
}

func demoKV() {
	kv := db.KV{}
	kv.Options.Dirpath = filepath.Join(dir, "kv")
	kv.Options.AutoCompact = false
	must(kv.Open())

	set := func(k, v string) { must2(kv.Set([]byte(k), []byte(v))) }
	set("a", "1")
	set("b", "2")
	set("c", "3")

	val, ok, err := kv.Get([]byte("b"))
	must(err)
	fmt.Printf("Get(b) = %q, found=%v\n", string(val), ok)

	must2(kv.Del([]byte("b")))

	_, ok, _ = kv.Get([]byte("b"))
	fmt.Printf("Get(b) after Del = found=%v\n", ok)

	must2(kv.SetEx([]byte("c"), []byte("33"), db.ModeUpdate))
	fmt.Println("SetEx(c, ModeUpdate) OK")

	// Range via TX
	tx := kv.NewTX()
	start := []byte("a")
	stop := []byte("d")
	iter, err := tx.Range(start, stop, false)
	must(err)
	fmt.Print("Range(a, d):")
	for iter.Valid() {
		fmt.Printf(" %s=%s", string(iter.Key()), string(iter.Val()))
		must(iter.Next())
	}
	fmt.Println()
	tx.Abort()

	// Seek via TX
	tx2 := kv.NewTX()
	iter2, err := tx2.Seek([]byte("c"))
	must(err)
	if iter2.Valid() {
		fmt.Printf("Seek(c) = %s=%s\n", string(iter2.Key()), string(iter2.Val()))
	}
	tx2.Abort()

	must(kv.Close())
	fmt.Println("KV layer OK")
}

func demoTable() {
	dbinst := db.DB{}
	dbinst.KV.Options.Dirpath = filepath.Join(dir, "table")
	dbinst.KV.Options.AutoCompact = false
	must(dbinst.Open())

	// Schema with one primary key index
	schema := &db.Schema{
		Table: "user",
		Cols: []db.Column{
			{Name: "id", Type: db.TypeI64},
			{Name: "name", Type: db.TypeStr},
			{Name: "email", Type: db.TypeStr},
		},
		Indices: [][]int{{0}}, // primary key = id
	}

	// Insert
	row1 := db.Row{{Type: db.TypeI64, I64: 1}, {Type: db.TypeStr, Str: []byte("Alice")}, {Type: db.TypeStr, Str: []byte("alice@x.com")}}
	row2 := db.Row{{Type: db.TypeI64, I64: 2}, {Type: db.TypeStr, Str: []byte("Bob")}, {Type: db.TypeStr, Str: []byte("bob@x.com")}}

	must2(dbinst.Insert(schema, row1))
	must2(dbinst.Insert(schema, row2))
	fmt.Println("Inserted 2 rows")

	// Select by primary key
	out := db.Row{{Type: db.TypeI64}, {Type: db.TypeStr}, {Type: db.TypeStr}}
	out[0].I64 = 1
	ok, err := dbinst.Select(schema, out)
	must(err)
	fmt.Printf("Select(id=1): ok=%v, name=%s, email=%s\n", ok, string(out[1].Str), string(out[2].Str))

	// Update
	out[1].Str = []byte("Alice updated")
	must2(dbinst.Update(schema, out))

	ok, _ = dbinst.Select(schema, out)
	fmt.Printf("After update: name=%s\n", string(out[1].Str))

	// Upsert (new row)
	row3 := db.Row{{Type: db.TypeI64, I64: 3}, {Type: db.TypeStr, Str: []byte("Charlie")}, {Type: db.TypeStr, Str: []byte("charlie@x.com")}}
	must2(dbinst.Upsert(schema, row3))
	fmt.Println("Upserted row 3")

	// Delete
	must2(dbinst.Delete(schema, row2))
	ok, _ = dbinst.Select(schema, row2)
	fmt.Printf("After Delete(id=2): found=%v\n", ok)

	must(dbinst.Close())
	fmt.Println("Table CRUD OK")
}

func demoIndices() {
	dbinst := db.DB{}
	dbinst.KV.Options.Dirpath = filepath.Join(dir, "indices")
	dbinst.KV.Options.AutoCompact = false
	must(dbinst.Open())

	schema := &db.Schema{
		Table: "link",
		Cols: []db.Column{
			{Name: "time", Type: db.TypeI64},
			{Name: "src", Type: db.TypeStr},
			{Name: "dst", Type: db.TypeStr},
		},
		Indices: [][]int{{1, 2}, {0}}, // primary = (src, dst), secondary = time
	}

	must2(dbinst.Insert(schema, db.Row{
		{Type: db.TypeI64, I64: 100},
		{Type: db.TypeStr, Str: []byte("A")},
		{Type: db.TypeStr, Str: []byte("B")},
	}))
	must2(dbinst.Insert(schema, db.Row{
		{Type: db.TypeI64, I64: 200},
		{Type: db.TypeStr, Str: []byte("A")},
		{Type: db.TypeStr, Str: []byte("C")},
	}))
	fmt.Println("Inserted with secondary index")

	// Select by primary key
	out := db.Row{{Type: db.TypeI64}, {Type: db.TypeStr, Str: []byte("A")}, {Type: db.TypeStr, Str: []byte("B")}}
	ok, err := dbinst.Select(schema, out)
	must(err)
	fmt.Printf("Select by (src=A,dst=B): ok=%v, time=%d\n", ok, out[0].I64)

	must(dbinst.Close())
	fmt.Println("Multiple indices OK")
}

func demoTX() {
	kv := db.KV{}
	kv.Options.Dirpath = filepath.Join(dir, "tx")
	kv.Options.AutoCompact = false
	must(kv.Open())

	// Committed TX
	tx := kv.NewTX()
	must2(tx.Set([]byte("k1"), []byte("v1")))
	must(tx.Commit())

	// Aborted TX
	tx2 := kv.NewTX()
	must2(tx2.Set([]byte("k2"), []byte("v2")))
	tx2.Abort()

	// Verify abort: k2 should not exist
	_, ok, _ := kv.Get([]byte("k2"))
	fmt.Printf("After abort: k2 exists = %v (expected false)\n", ok)

	val, _, _ := kv.Get([]byte("k1"))
	fmt.Printf("Committed: k1 = %s\n", string(val))

	// Nested TX
	tx3 := kv.NewTX()
	nested := tx3.NewTX()
	must2(nested.Set([]byte("k3"), []byte("v3")))
	must(nested.Commit()) // commit nested
	must(tx3.Commit())    // commit parent

	val, _, _ = kv.Get([]byte("k3"))
	fmt.Printf("Nested TX: k3 = %s\n", string(val))

	must(kv.Close())
	fmt.Println("Transactions OK")
}

func demoIter() {
	dbinst := db.DB{}
	dbinst.KV.Options.Dirpath = filepath.Join(dir, "iter")
	dbinst.KV.Options.AutoCompact = false
	must(dbinst.Open())

	schema := &db.Schema{
		Table: "log",
		Cols: []db.Column{
			{Name: "ts", Type: db.TypeI64},
			{Name: "msg", Type: db.TypeStr},
		},
		Indices: [][]int{{0}},
	}

	for i := int64(10); i <= 50; i += 10 {
		row := db.Row{{Type: db.TypeI64, I64: i}, {Type: db.TypeStr, Str: []byte(fmt.Sprintf("event %d", i))}}
		must2(dbinst.Insert(schema, row))
	}

	// Seek by primary key prefix
	seekRow := db.Row{{Type: db.TypeI64, I64: 20}, {Type: db.TypeStr}}
	seekTX := dbinst.NewTX()
	iter, err := seekTX.Seek(schema, seekRow)
	must(err)
	fmt.Print("Seek(ts>=20):")
	for iter.Valid() {
		r := iter.Row()
		fmt.Printf(" ts=%d:%s", r[0].I64, string(r[1].Str))
		must(iter.Next())
	}
	fmt.Println()
	seekTX.Abort()

	// Range scan
	tx := dbinst.NewTX()
	rangeIter, err := tx.Range(schema, &db.RangeReq{
		StartCmp: db.OP_GE,
		StopCmp:  db.OP_LE,
		Start:    []db.Cell{{Type: db.TypeI64, I64: 30}},
		Stop:     []db.Cell{{Type: db.TypeI64, I64: 40}},
		IndexNo:  0,
	})
	must(err)
	fmt.Print("Range(30 <= ts <= 40):")
	for rangeIter.Valid() {
		r := rangeIter.Row()
		fmt.Printf(" ts=%d:%s", r[0].I64, string(r[1].Str))
		must(rangeIter.Next())
	}
	fmt.Println()
	tx.Abort()

	must(dbinst.Close())
	fmt.Println("Iteration OK")
}

func demoSQL() {
	dbinst := db.DB{}
	dbinst.KV.Options.Dirpath = filepath.Join(dir, "sql")
	dbinst.KV.Options.AutoCompact = false
	must(dbinst.Open())

	// CREATE TABLE via SQL parser
	p := db.NewParser("CREATE TABLE t (a int64, b string, c string, PRIMARY KEY (a));")
	stmt, err := p.Parse()
	must(err)
	_, err = dbinst.ExecStmt(stmt)
	must(err)
	fmt.Println("CREATE TABLE OK")

	// INSERT
	p = db.NewParser("INSERT INTO t VALUES (1, 'hello', 'world');")
	stmt, err = p.Parse()
	must(err)
	res, err := dbinst.ExecStmt(stmt)
	must(err)
	fmt.Printf("INSERT: updated=%d\n", res.Updated)

	// SELECT
	p = db.NewParser("SELECT a, b FROM t WHERE a = 1;")
	stmt, err = p.Parse()
	must(err)
	res, err = dbinst.ExecStmt(stmt)
	must(err)
	for _, row := range res.Values {
		fmt.Printf("SELECT: a=%d, b=%s\n", row[0].I64, string(row[1].Str))
	}

	// UPDATE
	p = db.NewParser("UPDATE t SET c = 'earth' WHERE a = 1;")
	stmt, err = p.Parse()
	must(err)
	res, err = dbinst.ExecStmt(stmt)
	must(err)
	fmt.Printf("UPDATE: updated=%d\n", res.Updated)

	// SELECT after update
	p = db.NewParser("SELECT c FROM t WHERE a = 1;")
	stmt, err = p.Parse()
	must(err)
	res, err = dbinst.ExecStmt(stmt)
	must(err)
	for _, row := range res.Values {
		fmt.Printf("SELECT after UPDATE: c=%s\n", string(row[0].Str))
	}

	// DELETE
	p = db.NewParser("DELETE FROM t WHERE a = 1;")
	stmt, err = p.Parse()
	must(err)
	res, err = dbinst.ExecStmt(stmt)
	must(err)
	fmt.Printf("DELETE: updated=%d\n", res.Updated)

	// SELECT with > range (insert a second row first)
	p = db.NewParser("INSERT INTO t VALUES (2, 'foo', 'bar');")
	stmt, err = p.Parse()
	must(err)
	_, err = dbinst.ExecStmt(stmt)
	must(err)
	p = db.NewParser("SELECT a, b FROM t WHERE a > 1;")
	stmt, err = p.Parse()
	must(err)
	res, err = dbinst.ExecStmt(stmt)
	must(err)
	for _, row := range res.Values {
		fmt.Printf("SELECT WHERE a>1: a=%d, b=%s\n", row[0].I64, string(row[1].Str))
	}

	must(dbinst.Close())
	fmt.Println("SQL OK")
}

func demoCompact() {
	kv := db.KV{}
	kv.Options.Dirpath = filepath.Join(dir, "compact")
	kv.Options.AutoCompact = true
	kv.Options.LogShreshold = 64 // low threshold to trigger compaction
	must(kv.Open())

	for i := 0; i < 100; i++ {
		key := fmt.Sprintf("key%03d", i)
		val := fmt.Sprintf("val%03d", i)
		must2(kv.Set([]byte(key), []byte(val)))
	}

	fmt.Println("Inserted 100 keys with auto-compact")
	must(kv.Compact())
	fmt.Println("Manual compact OK")

	for i := 0; i < 10; i++ {
		must2(kv.Del([]byte(fmt.Sprintf("key%03d", i))))
	}
	must(kv.Compact())
	fmt.Println("Compact after deletions OK")

	must(kv.Close())
	fmt.Println("Compaction OK")
}

func must(err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "FATAL: %v\n", err)
		os.RemoveAll(dir)
		os.Exit(1)
	}
}

func must2(_ bool, err error) {
	must(err)
}
