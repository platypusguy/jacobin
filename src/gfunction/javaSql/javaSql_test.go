/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaSql

import (
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/gfunction/javaUtil"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func initTestEnv(t *testing.T) {
	t.Helper()
	globals.InitGlobals("test")
	resetDriverManagerState()
}

func assertNoGErr(t *testing.T, res interface{}, label string) {
	t.Helper()
	if errBlk, ok := res.(*ghelpers.GErrBlk); ok {
		t.Fatalf("%s: unexpected GErrBlk (type=%d, msg=%s)", label, errBlk.ExceptionType, errBlk.ErrMsg)
	}
}

func assertSQLException(t *testing.T, res interface{}, label string) {
	t.Helper()
	errBlk, ok := res.(*ghelpers.GErrBlk)
	if !ok {
		t.Fatalf("%s: expected *ghelpers.GErrBlk(SQLException), got %T (%v)", label, res, res)
	}
	if errBlk.ExceptionType != excNames.SQLException {
		t.Fatalf("%s: expected excNames.SQLException (%d), got %d (%s)", label, excNames.SQLException, errBlk.ExceptionType, errBlk.ErrMsg)
	}
}

func TestSQLExceptionConstructorsAndChaining(t *testing.T) {
	initTestEnv(t)

	cls := sqlExceptionClassName
	ex1 := object.MakeEmptyObjectWithClassName(&cls)
	assertNoGErr(t, sqlExceptionInitReasonStateCode([]interface{}{
		ex1,
		object.StringObjectFromGoString("syntax error"),
		object.StringObjectFromGoString("42000"),
		int64(1064),
	}), "initReasonStateCode")

	if got := object.GoStringFromStringObject(sqlExceptionGetSQLState([]interface{}{ex1}).(*object.Object)); got != "42000" {
		t.Fatalf("expected SQLState 42000, got %q", got)
	}
	if got := sqlExceptionGetErrorCode([]interface{}{ex1}).(int64); got != 1064 {
		t.Fatalf("expected errorCode 1064, got %d", got)
	}
	if !object.IsNull(sqlExceptionGetNextException([]interface{}{ex1}).(*object.Object)) {
		t.Fatalf("expected nextException to be null")
	}

	// Chain two more exceptions
	ex2 := object.MakeEmptyObjectWithClassName(&cls)
	assertNoGErr(t, sqlExceptionInitReason([]interface{}{ex2, object.StringObjectFromGoString("second")}), "initReason")
	ex3 := object.MakeEmptyObjectWithClassName(&cls)
	assertNoGErr(t, sqlExceptionInitEmpty([]interface{}{ex3}), "initEmpty")

	assertNoGErr(t, sqlExceptionSetNextException([]interface{}{ex1, ex2}), "setNext ex2")
	assertNoGErr(t, sqlExceptionSetNextException([]interface{}{ex1, ex3}), "setNext ex3")

	if got := sqlExceptionGetNextException([]interface{}{ex1}); got != ex2 {
		t.Fatalf("expected ex1.next == ex2")
	}
	if got := sqlExceptionGetNextException([]interface{}{ex2}); got != ex3 {
		t.Fatalf("expected ex2.next == ex3")
	}

	// Cause constructor
	causeCls := "java/lang/RuntimeException"
	cause := object.MakeEmptyObjectWithClassName(&causeCls)
	cause.FieldTable["detailMessage"] = object.Field{Ftype: types.StringClassName, Fvalue: object.StringObjectFromGoString("root cause")}
	ex4 := object.MakeEmptyObjectWithClassName(&cls)
	assertNoGErr(t, sqlExceptionInitCause([]interface{}{ex4, cause}), "initCause")
	if got := sqlExceptionGetCause([]interface{}{ex4}); got != cause {
		t.Fatalf("expected cause to match")
	}
	if dm := object.GoStringFromStringObject(ex4.FieldTable["detailMessage"].Fvalue.(*object.Object)); dm != "root cause" {
		t.Fatalf("expected detailMessage 'root cause', got %q", dm)
	}

	// Full constructor
	ex5 := object.MakeEmptyObjectWithClassName(&cls)
	assertNoGErr(t, sqlExceptionInitFull([]interface{}{
		ex5,
		object.StringObjectFromGoString("full"),
		object.StringObjectFromGoString("08001"),
		int64(42),
		cause,
	}), "initFull")
	if got := sqlExceptionGetErrorCode([]interface{}{ex5}).(int64); got != 42 {
		t.Fatalf("expected errorCode 42, got %d", got)
	}

	// Iterator over ex1 -> ex2 -> ex3
	javaUtil.Load_Util_Iterator()
	iterObj := sqlExceptionIterator([]interface{}{ex1}).(*object.Object)
	hasNextFn := ghelpers.MethodSignatures["java/util/Iterator.hasNext()Z"].GFunction
	nextFn := ghelpers.MethodSignatures["java/util/Iterator.next()Ljava/lang/Object;"].GFunction
	count := 0
	for hasNextFn([]interface{}{iterObj}) == types.JavaBoolTrue {
		_ = nextFn([]interface{}{iterObj})
		count++
	}
	if count != 3 {
		t.Fatalf("expected 3 exceptions in iterator, got %d", count)
	}
}

func TestDriverManagerAndConnectionLifecycle(t *testing.T) {
	initTestEnv(t)

	// Invalid / null URLs
	assertSQLException(t, driverManagerGetConnection1([]interface{}{object.Null}), "null URL")
	assertSQLException(t, driverManagerGetConnection1([]interface{}{object.StringObjectFromGoString("http://example.com")}), "non-jdbc URL")

	// Login timeout & log writer/stream
	driverManagerSetLoginTimeout([]interface{}{int64(30)})
	if got := driverManagerGetLoginTimeout(nil).(int64); got != 30 {
		t.Fatalf("expected loginTimeout 30, got %d", got)
	}
	if !object.IsNull(driverManagerGetLogWriter(nil).(*object.Object)) {
		t.Fatalf("expected null logWriter")
	}

	// Valid connection (3-arg)
	connRes := driverManagerGetConnection3([]interface{}{
		object.StringObjectFromGoString("jdbc:sqlite::memory:"),
		object.StringObjectFromGoString("admin"),
		object.StringObjectFromGoString("secret"),
	})
	assertNoGErr(t, connRes, "getConnection3")
	conn := connRes.(*object.Object)

	if connectionIsClosed([]interface{}{conn}) != types.JavaBoolFalse {
		t.Fatalf("expected connection open")
	}
	if connectionIsValid([]interface{}{conn, int64(5)}) != types.JavaBoolTrue {
		t.Fatalf("expected connection valid")
	}
	if connectionGetAutoCommit([]interface{}{conn}) != types.JavaBoolTrue {
		t.Fatalf("expected default autoCommit=true")
	}
	if connectionGetTransactionIsolation([]interface{}{conn}).(int64) != connTransactionSerializable {
		t.Fatalf("expected default isolation SERIALIZABLE")
	}

	// Setters & getters
	assertNoGErr(t, connectionSetTransactionIsolation([]interface{}{conn, connTransactionReadCommitted}), "setIsolation")
	if connectionGetTransactionIsolation([]interface{}{conn}).(int64) != connTransactionReadCommitted {
		t.Fatalf("expected READ_COMMITTED")
	}
	assertSQLException(t, connectionSetTransactionIsolation([]interface{}{conn, int64(999)}), "invalid isolation")

	assertNoGErr(t, connectionSetCatalog([]interface{}{conn, object.StringObjectFromGoString("mydb")}), "setCatalog")
	if got := object.GoStringFromStringObject(connectionGetCatalog([]interface{}{conn}).(*object.Object)); got != "mydb" {
		t.Fatalf("expected catalog 'mydb', got %q", got)
	}

	assertNoGErr(t, connectionSetSchema([]interface{}{conn, object.StringObjectFromGoString("public")}), "setSchema")
	if got := object.GoStringFromStringObject(connectionGetSchema([]interface{}{conn}).(*object.Object)); got != "public" {
		t.Fatalf("expected schema 'public', got %q", got)
	}

	assertNoGErr(t, connectionSetClientInfoKey([]interface{}{conn, object.StringObjectFromGoString("app"), object.StringObjectFromGoString("jacobin")}), "setClientInfo")
	if got := object.GoStringFromStringObject(connectionGetClientInfoKey([]interface{}{conn, object.StringObjectFromGoString("app")}).(*object.Object)); got != "jacobin" {
		t.Fatalf("expected clientInfo 'jacobin', got %q", got)
	}

	// commit/rollback while autoCommit=true should fail
	assertSQLException(t, connectionCommit([]interface{}{conn}), "commit with autoCommit=true")
	assertSQLException(t, connectionRollback([]interface{}{conn}), "rollback with autoCommit=true")

	// Close connection
	assertNoGErr(t, connectionClose([]interface{}{conn}), "close")
	if connectionIsClosed([]interface{}{conn}) != types.JavaBoolTrue {
		t.Fatalf("expected connection closed")
	}
	if connectionIsValid([]interface{}{conn, int64(0)}) != types.JavaBoolFalse {
		t.Fatalf("expected closed connection not valid")
	}
	assertSQLException(t, connectionCreateStatement0([]interface{}{conn}), "createStatement on closed connection")
}

func TestEndToEndCRUDAndResultSet(t *testing.T) {
	initTestEnv(t)

	conn := driverManagerGetConnection1([]interface{}{object.StringObjectFromGoString("jdbc:sqlite::memory:")}).(*object.Object)
	stmt := connectionCreateStatement0([]interface{}{conn}).(*object.Object)

	// CREATE TABLE
	execRes := statementExecute([]interface{}{stmt, object.StringObjectFromGoString(
		"CREATE TABLE users (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL, age INT, salary DOUBLE, active BOOLEAN, note TEXT)",
	)})
	assertNoGErr(t, execRes, "CREATE TABLE")
	if execRes != types.JavaBoolFalse {
		t.Fatalf("expected execute(CREATE TABLE) == false")
	}

	// INSERT rows
	u1 := statementExecuteUpdate([]interface{}{stmt, object.StringObjectFromGoString(
		"INSERT INTO users (name, age, salary, active, note) VALUES ('Alice', 30, 75000.5, true, 'lead'), ('Bob', 25, 62000.25, false, NULL)",
	)})
	assertNoGErr(t, u1, "INSERT 2 rows")
	if u1.(int64) != 2 {
		t.Fatalf("expected 2 inserted rows, got %d", u1.(int64))
	}

	// Generated keys
	gkRS := statementGetGeneratedKeys([]interface{}{stmt}).(*object.Object)
	if resultSetNext([]interface{}{gkRS}) != types.JavaBoolTrue {
		t.Fatalf("expected generated key row")
	}
	if gk := resultSetGetIntByIdx([]interface{}{gkRS, int64(1)}).(int64); gk != 2 {
		t.Fatalf("expected last generated key 2, got %d", gk)
	}
	resultSetClose([]interface{}{gkRS})

	// SELECT & verify typed getters
	rs := statementExecuteQuery([]interface{}{stmt, object.StringObjectFromGoString(
		"SELECT id, name, age, salary, active, note FROM users ORDER BY id ASC",
	)}).(*object.Object)

	if resultSetIsBeforeFirst([]interface{}{rs}) != types.JavaBoolTrue {
		t.Fatalf("expected isBeforeFirst == true")
	}

	// Row 1: Alice
	if resultSetNext([]interface{}{rs}) != types.JavaBoolTrue {
		t.Fatalf("expected row 1")
	}
	if resultSetIsFirst([]interface{}{rs}) != types.JavaBoolTrue {
		t.Fatalf("expected isFirst == true")
	}
	if resultSetGetRow([]interface{}{rs}).(int64) != 1 {
		t.Fatalf("expected row num 1")
	}
	if got := resultSetGetIntByIdx([]interface{}{rs, int64(1)}).(int64); got != 1 {
		t.Fatalf("expected id=1, got %d", got)
	}
	if got := object.GoStringFromStringObject(resultSetGetStringByLabel([]interface{}{rs, object.StringObjectFromGoString("NAME")}).(*object.Object)); got != "Alice" {
		t.Fatalf("expected name=Alice, got %q", got)
	}
	if got := resultSetGetShortByLabel([]interface{}{rs, object.StringObjectFromGoString("age")}).(int64); got != 30 {
		t.Fatalf("expected age=30, got %d", got)
	}
	if got := resultSetGetDoubleByLabel([]interface{}{rs, object.StringObjectFromGoString("salary")}).(float64); math.Abs(got-75000.5) > 1e-6 {
		t.Fatalf("expected salary=75000.5, got %v", got)
	}
	if got := resultSetGetBooleanByLabel([]interface{}{rs, object.StringObjectFromGoString("active")}); got != types.JavaBoolTrue {
		t.Fatalf("expected active=true")
	}
	if resultSetWasNull([]interface{}{rs}) != types.JavaBoolFalse {
		t.Fatalf("expected wasNull=false")
	}

	// Row 2: Bob (with NULL note)
	if resultSetNext([]interface{}{rs}) != types.JavaBoolTrue {
		t.Fatalf("expected row 2")
	}
	if resultSetIsLast([]interface{}{rs}) != types.JavaBoolTrue {
		t.Fatalf("expected isLast == true")
	}
	noteVal := resultSetGetStringByLabel([]interface{}{rs, object.StringObjectFromGoString("note")}).(*object.Object)
	if !object.IsNull(noteVal) {
		t.Fatalf("expected NULL note")
	}
	if resultSetWasNull([]interface{}{rs}) != types.JavaBoolTrue {
		t.Fatalf("expected wasNull=true after reading NULL")
	}
	if got := resultSetGetBooleanByLabel([]interface{}{rs, object.StringObjectFromGoString("active")}); got != types.JavaBoolFalse {
		t.Fatalf("expected Bob active=false")
	}

	// Cursor scrolling: previous, first, last, absolute, relative
	if resultSetPrevious([]interface{}{rs}) != types.JavaBoolTrue || resultSetGetRow([]interface{}{rs}).(int64) != 1 {
		t.Fatalf("expected previous() to move to row 1")
	}
	if resultSetAbsolute([]interface{}{rs, int64(-1)}) != types.JavaBoolTrue || resultSetGetRow([]interface{}{rs}).(int64) != 2 {
		t.Fatalf("expected absolute(-1) to move to row 2")
	}
	if resultSetNext([]interface{}{rs}) != types.JavaBoolFalse {
		t.Fatalf("expected next() after last row to return false")
	}
	if resultSetIsAfterLast([]interface{}{rs}) != types.JavaBoolTrue {
		t.Fatalf("expected isAfterLast == true")
	}

	// Error paths on ResultSet
	assertSQLException(t, resultSetGetIntByIdx([]interface{}{rs, int64(1)}), "getInt after last")
	resultSetFirst([]interface{}{rs})
	assertSQLException(t, resultSetGetIntByIdx([]interface{}{rs, int64(99)}), "out of bounds col index")
	assertSQLException(t, resultSetGetStringByLabel([]interface{}{rs, object.StringObjectFromGoString("nonexistent")}), "missing col label")

	// UPDATE and DELETE
	upd := statementExecuteUpdate([]interface{}{stmt, object.StringObjectFromGoString("UPDATE users SET age = age + 1 WHERE name = 'Alice'")})
	assertNoGErr(t, upd, "UPDATE")
	if upd.(int64) != 1 {
		t.Fatalf("expected 1 updated row, got %d", upd.(int64))
	}

	del := statementExecuteUpdate([]interface{}{stmt, object.StringObjectFromGoString("DELETE FROM users WHERE name = 'Bob'")})
	assertNoGErr(t, del, "DELETE")
	if del.(int64) != 1 {
		t.Fatalf("expected 1 deleted row, got %d", del.(int64))
	}

	rs2 := statementExecuteQuery([]interface{}{stmt, object.StringObjectFromGoString("SELECT COUNT(*), MAX(age) FROM users")}).(*object.Object)
	if resultSetNext([]interface{}{rs2}) != types.JavaBoolTrue {
		t.Fatalf("expected aggregate row")
	}
	if resultSetGetLongByIdx([]interface{}{rs2, int64(1)}).(int64) != 1 {
		t.Fatalf("expected count=1")
	}
	if resultSetGetIntByIdx([]interface{}{rs2, int64(2)}).(int64) != 31 {
		t.Fatalf("expected max(age)=31")
	}

	connectionClose([]interface{}{conn})
}

func TestTransactionsAndBatchAndJoins(t *testing.T) {
	initTestEnv(t)

	conn := driverManagerGetConnection1([]interface{}{object.StringObjectFromGoString("jdbc:sqlite::memory:")}).(*object.Object)
	stmt := connectionCreateStatement0([]interface{}{conn}).(*object.Object)

	assertNoGErr(t, statementExecute([]interface{}{stmt, object.StringObjectFromGoString("CREATE TABLE dept (id INT PRIMARY KEY, dname TEXT)")}), "create dept")
	assertNoGErr(t, statementExecute([]interface{}{stmt, object.StringObjectFromGoString("CREATE TABLE emp (id INT PRIMARY KEY, ename TEXT, dept_id INT, pay INT)")}), "create emp")

	// Batch insert
	assertNoGErr(t, statementAddBatch([]interface{}{stmt, object.StringObjectFromGoString("INSERT INTO dept VALUES (1, 'Eng')")}), "batch 1")
	assertNoGErr(t, statementAddBatch([]interface{}{stmt, object.StringObjectFromGoString("INSERT INTO dept VALUES (2, 'Sales')")}), "batch 2")
	assertNoGErr(t, statementAddBatch([]interface{}{stmt, object.StringObjectFromGoString("INSERT INTO emp VALUES (10, 'Alice', 1, 100)")}), "batch 3")
	assertNoGErr(t, statementAddBatch([]interface{}{stmt, object.StringObjectFromGoString("INSERT INTO emp VALUES (11, 'Bob', 1, 120)")}), "batch 4")
	assertNoGErr(t, statementAddBatch([]interface{}{stmt, object.StringObjectFromGoString("INSERT INTO emp VALUES (12, 'Carol', 2, 90)")}), "batch 5")

	batchRes := statementExecuteBatch([]interface{}{stmt}).(*object.Object)
	counts := batchRes.FieldTable["value"].Fvalue.([]int64)
	if len(counts) != 5 {
		t.Fatalf("expected 5 batch results, got %d", len(counts))
	}
	for i, c := range counts {
		if c != 1 {
			t.Fatalf("batch[%d] expected 1, got %d", i, c)
		}
	}

	// Transaction rollback test
	assertNoGErr(t, connectionSetAutoCommit([]interface{}{conn, types.JavaBoolFalse}), "autoCommit=false")
	assertNoGErr(t, statementExecuteUpdate([]interface{}{stmt, object.StringObjectFromGoString("INSERT INTO emp VALUES (13, 'Dave', 2, 80)")}), "insert in tx")
	assertNoGErr(t, connectionRollback([]interface{}{conn}), "rollback")

	rsCount := statementExecuteQuery([]interface{}{stmt, object.StringObjectFromGoString("SELECT COUNT(*) FROM emp")}).(*object.Object)
	resultSetNext([]interface{}{rsCount})
	if got := resultSetGetIntByIdx([]interface{}{rsCount, int64(1)}).(int64); got != 3 {
		t.Fatalf("expected 3 rows after rollback, got %d", got)
	}

	// Transaction commit test
	assertNoGErr(t, statementExecuteUpdate([]interface{}{stmt, object.StringObjectFromGoString("INSERT INTO emp VALUES (13, 'Dave', 2, 80)")}), "insert in tx2")
	assertNoGErr(t, connectionCommit([]interface{}{conn}), "commit")
	assertNoGErr(t, connectionSetAutoCommit([]interface{}{conn, types.JavaBoolTrue}), "autoCommit=true")

	// JOIN + GROUP BY + HAVING + ORDER BY
	rsJoin := statementExecuteQuery([]interface{}{stmt, object.StringObjectFromGoString(
		"SELECT d.dname, COUNT(e.id) AS cnt, SUM(e.pay) AS total FROM dept d INNER JOIN emp e ON d.id = e.dept_id GROUP BY d.dname HAVING SUM(e.pay) > 100 ORDER BY total DESC",
	)}).(*object.Object)

	if resultSetNext([]interface{}{rsJoin}) != types.JavaBoolTrue {
		t.Fatalf("expected Eng row")
	}
	if dname := object.GoStringFromStringObject(resultSetGetStringByIdx([]interface{}{rsJoin, int64(1)}).(*object.Object)); dname != "Eng" {
		t.Fatalf("expected Eng, got %q", dname)
	}
	if total := resultSetGetIntByLabel([]interface{}{rsJoin, object.StringObjectFromGoString("total")}).(int64); total != 220 {
		t.Fatalf("expected Eng total=220, got %d", total)
	}

	if resultSetNext([]interface{}{rsJoin}) != types.JavaBoolTrue {
		t.Fatalf("expected Sales row")
	}
	if dname := object.GoStringFromStringObject(resultSetGetStringByIdx([]interface{}{rsJoin, int64(1)}).(*object.Object)); dname != "Sales" {
		t.Fatalf("expected Sales, got %q", dname)
	}
	if total := resultSetGetIntByLabel([]interface{}{rsJoin, object.StringObjectFromGoString("total")}).(int64); total != 170 {
		t.Fatalf("expected Sales total=170, got %d", total)
	}

	// Read-only mode prevents writes, including writes hidden behind a CTE or PRAGMA.
	assertNoGErr(t, connectionSetReadOnly([]interface{}{conn, types.JavaBoolTrue}), "setReadOnly")
	assertSQLException(t, statementExecuteUpdate([]interface{}{stmt, object.StringObjectFromGoString("DELETE FROM emp")}), "write on read-only conn")
	assertSQLException(t, statementExecuteUpdate([]interface{}{stmt, object.StringObjectFromGoString(
		"WITH doomed AS (SELECT id FROM emp WHERE id = 10) DELETE FROM emp WHERE id IN (SELECT id FROM doomed)",
	)}), "WITH DELETE on read-only conn")
	assertSQLException(t, statementExecute([]interface{}{stmt, object.StringObjectFromGoString("PRAGMA user_version = 77")}), "mutating PRAGMA on read-only conn")

	countRS := statementExecuteQuery([]interface{}{stmt, object.StringObjectFromGoString("SELECT COUNT(*) FROM emp WHERE id = 10")}).(*object.Object)
	if resultSetNext([]interface{}{countRS}) != types.JavaBoolTrue || resultSetGetIntByIdx([]interface{}{countRS, int64(1)}).(int64) != 1 {
		t.Fatalf("read-only write attempts modified emp")
	}
	resultSetClose([]interface{}{countRS})

	// Read-only CTEs and read-only PRAGMAs remain available.
	assertNoGErr(t, statementExecute([]interface{}{stmt, object.StringObjectFromGoString(
		"WITH selected AS (SELECT id FROM emp WHERE id = 10) SELECT id FROM selected",
	)}), "WITH SELECT on read-only conn")
	cteRS := statementGetResultSet([]interface{}{stmt}).(*object.Object)
	if resultSetNext([]interface{}{cteRS}) != types.JavaBoolTrue {
		t.Fatalf("expected row from read-only CTE")
	}
	resultSetClose([]interface{}{cteRS})

	assertNoGErr(t, statementExecute([]interface{}{stmt, object.StringObjectFromGoString("PRAGMA user_version")}), "read-only PRAGMA")
	pragmaRS := statementGetResultSet([]interface{}{stmt}).(*object.Object)
	if resultSetNext([]interface{}{pragmaRS}) != types.JavaBoolTrue || resultSetGetIntByIdx([]interface{}{pragmaRS, int64(1)}).(int64) != 0 {
		t.Fatalf("read-only PRAGMA should report unchanged user_version")
	}
	resultSetClose([]interface{}{pragmaRS})

	connectionClose([]interface{}{conn})
}

func TestFileBackedPersistence(t *testing.T) {
	initTestEnv(t)

	tmpDir := t.TempDir()
	dbFile := filepath.Join(tmpDir, "test_jacobin.db")
	url := "jdbc:sqlite:" + dbFile

	conn1 := driverManagerGetConnection1([]interface{}{object.StringObjectFromGoString(url)}).(*object.Object)
	stmt1 := connectionCreateStatement0([]interface{}{conn1}).(*object.Object)
	assertNoGErr(t, statementExecute([]interface{}{stmt1, object.StringObjectFromGoString("CREATE TABLE kv (k TEXT PRIMARY KEY, v TEXT)")}), "create kv")
	assertNoGErr(t, statementExecuteUpdate([]interface{}{stmt1, object.StringObjectFromGoString("INSERT INTO kv VALUES ('hello', 'world')")}), "insert kv")
	connectionClose([]interface{}{conn1})

	if _, err := os.Stat(dbFile); err != nil {
		t.Fatalf("expected persisted db file to exist: %v", err)
	}

	conn2 := driverManagerGetConnection1([]interface{}{object.StringObjectFromGoString(url)}).(*object.Object)
	stmt2 := connectionCreateStatement0([]interface{}{conn2}).(*object.Object)
	rs := statementExecuteQuery([]interface{}{stmt2, object.StringObjectFromGoString("SELECT v FROM kv WHERE k = 'hello'")}).(*object.Object)
	if resultSetNext([]interface{}{rs}) != types.JavaBoolTrue {
		t.Fatalf("expected persisted row")
	}
	if got := object.GoStringFromStringObject(resultSetGetStringByIdx([]interface{}{rs, int64(1)}).(*object.Object)); got != "world" {
		t.Fatalf("expected 'world', got %q", got)
	}
	connectionClose([]interface{}{conn2})
}

func TestStatementHelpersAndCloseOnCompletion(t *testing.T) {
	initTestEnv(t)

	conn := driverManagerGetConnection1([]interface{}{object.StringObjectFromGoString("jdbc:sqlite::memory:")}).(*object.Object)
	stmt := connectionCreateStatement0([]interface{}{conn}).(*object.Object)

	// enquoteLiteral / enquoteIdentifier / isSimpleIdentifier
	lit := object.GoStringFromStringObject(statementEnquoteLiteral([]interface{}{stmt, object.StringObjectFromGoString("O'Brien")}).(*object.Object))
	if lit != "'O''Brien'" {
		t.Fatalf("expected 'O''Brien', got %q", lit)
	}
	if statementIsSimpleIdentifier([]interface{}{stmt, object.StringObjectFromGoString("valid_col1")}) != types.JavaBoolTrue {
		t.Fatalf("expected valid_col1 to be simple identifier")
	}
	if statementIsSimpleIdentifier([]interface{}{stmt, object.StringObjectFromGoString("bad col")}) != types.JavaBoolFalse {
		t.Fatalf("expected 'bad col' not to be simple identifier")
	}
	idQ := object.GoStringFromStringObject(statementEnquoteIdentifier([]interface{}{stmt, object.StringObjectFromGoString("my col"), types.JavaBoolFalse}).(*object.Object))
	if idQ != `"my col"` {
		t.Fatalf("expected \"my col\", got %q", idQ)
	}

	// closeOnCompletion
	assertNoGErr(t, statementCloseOnCompletion([]interface{}{stmt}), "closeOnCompletion")
	if statementIsCloseOnCompletion([]interface{}{stmt}) != types.JavaBoolTrue {
		t.Fatalf("expected isCloseOnCompletion == true")
	}
	rs := statementExecuteQuery([]interface{}{stmt, object.StringObjectFromGoString("SELECT 42 AS answer")}).(*object.Object)
	if resultSetNext([]interface{}{rs}) != types.JavaBoolTrue {
		t.Fatalf("expected row")
	}
	if got := resultSetGetIntByLabel([]interface{}{rs, object.StringObjectFromGoString("answer")}).(int64); got != 42 {
		t.Fatalf("expected 42, got %d", got)
	}
	resultSetClose([]interface{}{rs})
	if statementIsClosed([]interface{}{stmt}) != types.JavaBoolTrue {
		t.Fatalf("expected statement to auto-close on ResultSet completion")
	}

	connectionClose([]interface{}{conn})
}
