/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaSql

import (
	"fmt"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/gfunction/javaMath"
	"jacobin/src/object"
	"jacobin/src/statics"
	"jacobin/src/types"
	"strconv"
	"strings"
	"sync"
)

var resultSetClassName = "java/sql/ResultSet"

const (
	rsFetchForward          int64 = 1000
	rsFetchReverse          int64 = 1001
	rsFetchUnknown          int64 = 1002
	rsTypeForwardOnly       int64 = 1003
	rsTypeScrollInsensitive int64 = 1004
	rsTypeScrollSensitive   int64 = 1005
	rsConcurReadOnly        int64 = 1007
	rsConcurUpdatable       int64 = 1008
	rsHoldCursorsOverCommit int64 = 1
	rsCloseCursorsAtCommit  int64 = 2
)

const rsStateField = "sqlRSState"

type sqlResultSetState struct {
	mu             sync.Mutex
	stmtObj        *object.Object
	stmt           *sqlStatementState
	columns        []string
	colIndexMap    map[string]int // lowercase col name -> 0-based index
	rows           [][]any
	cursor         int // -1 = before first, 0..len(rows)-1 = valid row, len(rows) = after last
	wasNull        bool
	closed         bool
	fetchDirection int64
	fetchSize      int64
	rsType         int64
	rsConcurrency  int64
	rsHoldability  int64
}

func newResultSetObject(stmtObj *object.Object, stmt *sqlStatementState, columns []string, rows [][]any) (*object.Object, *sqlResultSetState) {
	idxMap := make(map[string]int, len(columns))
	for i, c := range columns {
		low := strings.ToLower(c)
		if _, exists := idxMap[low]; !exists {
			idxMap[low] = i
		}
	}
	rsType := rsTypeForwardOnly
	rsConcur := rsConcurReadOnly
	rsHold := rsHoldCursorsOverCommit
	fetchDir := rsFetchForward
	fetchSz := int64(0)
	if stmt != nil {
		rsType = stmt.rsType
		rsConcur = stmt.rsConcurrency
		rsHold = stmt.rsHoldability
		fetchDir = stmt.fetchDirection
		fetchSz = stmt.fetchSize
	}
	st := &sqlResultSetState{
		stmtObj:        stmtObj,
		stmt:           stmt,
		columns:        columns,
		colIndexMap:    idxMap,
		rows:           rows,
		cursor:         -1,
		wasNull:        false,
		closed:         false,
		fetchDirection: fetchDir,
		fetchSize:      fetchSz,
		rsType:         rsType,
		rsConcurrency:  rsConcur,
		rsHoldability:  rsHold,
	}
	obj := object.MakeEmptyObjectWithClassName(&resultSetClassName)
	obj.FieldTable[rsStateField] = object.Field{Ftype: types.Ref, Fvalue: st}
	return obj, st
}

func (rs *sqlResultSetState) closeInternal() {
	rs.mu.Lock()
	rs.closed = true
	rs.mu.Unlock()
}

func getResultSetState(param interface{}) (*sqlResultSetState, interface{}) {
	obj, ok := param.(*object.Object)
	if !ok || object.IsNull(obj) {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, "ResultSet: object is null")
	}
	obj.ThMutex.RLock()
	fld, exists := obj.FieldTable[rsStateField]
	obj.ThMutex.RUnlock()
	if !exists {
		return nil, ghelpers.GetGErrBlk(excNames.SQLException, "ResultSet: invalid ResultSet state")
	}
	st, ok := fld.Fvalue.(*sqlResultSetState)
	if !ok || st == nil {
		return nil, ghelpers.GetGErrBlk(excNames.SQLException, "ResultSet: invalid ResultSet state")
	}
	return st, nil
}

func resultSetClinit([]interface{}) interface{} {
	_ = statics.AddStatic("java/sql/ResultSet.FETCH_FORWARD", statics.Static{Type: types.Int, Value: rsFetchForward})
	_ = statics.AddStatic("java/sql/ResultSet.FETCH_REVERSE", statics.Static{Type: types.Int, Value: rsFetchReverse})
	_ = statics.AddStatic("java/sql/ResultSet.FETCH_UNKNOWN", statics.Static{Type: types.Int, Value: rsFetchUnknown})
	_ = statics.AddStatic("java/sql/ResultSet.TYPE_FORWARD_ONLY", statics.Static{Type: types.Int, Value: rsTypeForwardOnly})
	_ = statics.AddStatic("java/sql/ResultSet.TYPE_SCROLL_INSENSITIVE", statics.Static{Type: types.Int, Value: rsTypeScrollInsensitive})
	_ = statics.AddStatic("java/sql/ResultSet.TYPE_SCROLL_SENSITIVE", statics.Static{Type: types.Int, Value: rsTypeScrollSensitive})
	_ = statics.AddStatic("java/sql/ResultSet.CONCUR_READ_ONLY", statics.Static{Type: types.Int, Value: rsConcurReadOnly})
	_ = statics.AddStatic("java/sql/ResultSet.CONCUR_UPDATABLE", statics.Static{Type: types.Int, Value: rsConcurUpdatable})
	_ = statics.AddStatic("java/sql/ResultSet.HOLD_CURSORS_OVER_COMMIT", statics.Static{Type: types.Int, Value: rsHoldCursorsOverCommit})
	_ = statics.AddStatic("java/sql/ResultSet.CLOSE_CURSORS_AT_COMMIT", statics.Static{Type: types.Int, Value: rsCloseCursorsAtCommit})
	return nil
}

// Load_Sql_ResultSet registers java.sql.ResultSet methods.
func Load_Sql_ResultSet() {
	ghelpers.MethodSignatures["java/sql/ResultSet.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: resultSetClinit}

	// Cursor navigation
	ghelpers.MethodSignatures["java/sql/ResultSet.next()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: resultSetNext}
	ghelpers.MethodSignatures["java/sql/ResultSet.previous()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: resultSetPrevious}
	ghelpers.MethodSignatures["java/sql/ResultSet.first()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: resultSetFirst}
	ghelpers.MethodSignatures["java/sql/ResultSet.last()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: resultSetLast}
	ghelpers.MethodSignatures["java/sql/ResultSet.beforeFirst()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: resultSetBeforeFirst}
	ghelpers.MethodSignatures["java/sql/ResultSet.afterLast()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: resultSetAfterLast}
	ghelpers.MethodSignatures["java/sql/ResultSet.isBeforeFirst()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: resultSetIsBeforeFirst}
	ghelpers.MethodSignatures["java/sql/ResultSet.isAfterLast()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: resultSetIsAfterLast}
	ghelpers.MethodSignatures["java/sql/ResultSet.isFirst()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: resultSetIsFirst}
	ghelpers.MethodSignatures["java/sql/ResultSet.isLast()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: resultSetIsLast}
	ghelpers.MethodSignatures["java/sql/ResultSet.absolute(I)Z"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: resultSetAbsolute}
	ghelpers.MethodSignatures["java/sql/ResultSet.relative(I)Z"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: resultSetRelative}
	ghelpers.MethodSignatures["java/sql/ResultSet.getRow()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: resultSetGetRow}

	// Lifecycle & metadata
	ghelpers.MethodSignatures["java/sql/ResultSet.close()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: resultSetClose}
	ghelpers.MethodSignatures["java/sql/ResultSet.isClosed()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: resultSetIsClosed}
	ghelpers.MethodSignatures["java/sql/ResultSet.wasNull()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: resultSetWasNull}
	ghelpers.MethodSignatures["java/sql/ResultSet.findColumn(Ljava/lang/String;)I"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: resultSetFindColumn}
	ghelpers.MethodSignatures["java/sql/ResultSet.getStatement()Ljava/sql/Statement;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: resultSetGetStatement}
	ghelpers.MethodSignatures["java/sql/ResultSet.getType()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: resultSetGetType}
	ghelpers.MethodSignatures["java/sql/ResultSet.getConcurrency()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: resultSetGetConcurrency}
	ghelpers.MethodSignatures["java/sql/ResultSet.getHoldability()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: resultSetGetHoldability}
	ghelpers.MethodSignatures["java/sql/ResultSet.getFetchDirection()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: resultSetGetFetchDirection}
	ghelpers.MethodSignatures["java/sql/ResultSet.setFetchDirection(I)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: resultSetSetFetchDirection}
	ghelpers.MethodSignatures["java/sql/ResultSet.getFetchSize()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: resultSetGetFetchSize}
	ghelpers.MethodSignatures["java/sql/ResultSet.setFetchSize(I)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: resultSetSetFetchSize}
	ghelpers.MethodSignatures["java/sql/ResultSet.getWarnings()Ljava/sql/SQLWarning;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: resultSetGetWarnings}
	ghelpers.MethodSignatures["java/sql/ResultSet.clearWarnings()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: resultSetClearWarnings}
	ghelpers.MethodSignatures["java/sql/ResultSet.getCursorName()Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: resultSetGetCursorName}

	// Getters by 1-based column index
	ghelpers.MethodSignatures["java/sql/ResultSet.getString(I)Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: resultSetGetStringByIdx}
	ghelpers.MethodSignatures["java/sql/ResultSet.getNString(I)Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: resultSetGetStringByIdx}
	ghelpers.MethodSignatures["java/sql/ResultSet.getBoolean(I)Z"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: resultSetGetBooleanByIdx}
	ghelpers.MethodSignatures["java/sql/ResultSet.getByte(I)B"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: resultSetGetByteByIdx}
	ghelpers.MethodSignatures["java/sql/ResultSet.getShort(I)S"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: resultSetGetShortByIdx}
	ghelpers.MethodSignatures["java/sql/ResultSet.getInt(I)I"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: resultSetGetIntByIdx}
	ghelpers.MethodSignatures["java/sql/ResultSet.getLong(I)J"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: resultSetGetLongByIdx}
	ghelpers.MethodSignatures["java/sql/ResultSet.getFloat(I)F"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: resultSetGetFloatByIdx}
	ghelpers.MethodSignatures["java/sql/ResultSet.getDouble(I)D"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: resultSetGetDoubleByIdx}
	ghelpers.MethodSignatures["java/sql/ResultSet.getBytes(I)[B"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: resultSetGetBytesByIdx}
	ghelpers.MethodSignatures["java/sql/ResultSet.getBigDecimal(I)Ljava/math/BigDecimal;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: resultSetGetBigDecimalByIdx}
	ghelpers.MethodSignatures["java/sql/ResultSet.getBigDecimal(II)Ljava/math/BigDecimal;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: resultSetGetBigDecimalByIdx}
	ghelpers.MethodSignatures["java/sql/ResultSet.getObject(I)Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: resultSetGetObjectByIdx}

	// Getters by column label
	ghelpers.MethodSignatures["java/sql/ResultSet.getString(Ljava/lang/String;)Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: resultSetGetStringByLabel}
	ghelpers.MethodSignatures["java/sql/ResultSet.getNString(Ljava/lang/String;)Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: resultSetGetStringByLabel}
	ghelpers.MethodSignatures["java/sql/ResultSet.getBoolean(Ljava/lang/String;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: resultSetGetBooleanByLabel}
	ghelpers.MethodSignatures["java/sql/ResultSet.getByte(Ljava/lang/String;)B"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: resultSetGetByteByLabel}
	ghelpers.MethodSignatures["java/sql/ResultSet.getShort(Ljava/lang/String;)S"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: resultSetGetShortByLabel}
	ghelpers.MethodSignatures["java/sql/ResultSet.getInt(Ljava/lang/String;)I"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: resultSetGetIntByLabel}
	ghelpers.MethodSignatures["java/sql/ResultSet.getLong(Ljava/lang/String;)J"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: resultSetGetLongByLabel}
	ghelpers.MethodSignatures["java/sql/ResultSet.getFloat(Ljava/lang/String;)F"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: resultSetGetFloatByLabel}
	ghelpers.MethodSignatures["java/sql/ResultSet.getDouble(Ljava/lang/String;)D"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: resultSetGetDoubleByLabel}
	ghelpers.MethodSignatures["java/sql/ResultSet.getBytes(Ljava/lang/String;)[B"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: resultSetGetBytesByLabel}
	ghelpers.MethodSignatures["java/sql/ResultSet.getBigDecimal(Ljava/lang/String;)Ljava/math/BigDecimal;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: resultSetGetBigDecimalByLabel}
	ghelpers.MethodSignatures["java/sql/ResultSet.getBigDecimal(Ljava/lang/String;I)Ljava/math/BigDecimal;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: resultSetGetBigDecimalByLabel}
	ghelpers.MethodSignatures["java/sql/ResultSet.getObject(Ljava/lang/String;)Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: resultSetGetObjectByLabel}

	// Wrapper & Object
	ghelpers.MethodSignatures["java/sql/ResultSet.isWrapperFor(Ljava/lang/Class;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: sqlIsWrapperFor}
	ghelpers.MethodSignatures["java/sql/ResultSet.unwrap(Ljava/lang/Class;)Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: sqlUnwrap}
	ghelpers.MethodSignatures["java/sql/ResultSet.toString()Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: resultSetToString}
}

// ---------------- Cursor Navigation ----------------

func resultSetNext(params []interface{}) interface{} {
	rs, errBlk := getResultSetState(params[0])
	if errBlk != nil {
		return errBlk
	}
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if rs.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "ResultSet is closed")
	}
	if rs.cursor < len(rs.rows) {
		rs.cursor++
	}
	if rs.cursor >= 0 && rs.cursor < len(rs.rows) {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func resultSetPrevious(params []interface{}) interface{} {
	rs, errBlk := getResultSetState(params[0])
	if errBlk != nil {
		return errBlk
	}
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if rs.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "ResultSet is closed")
	}
	if rs.cursor >= 0 {
		rs.cursor--
	}
	if rs.cursor >= 0 && rs.cursor < len(rs.rows) {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func resultSetFirst(params []interface{}) interface{} {
	rs, errBlk := getResultSetState(params[0])
	if errBlk != nil {
		return errBlk
	}
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if rs.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "ResultSet is closed")
	}
	if len(rs.rows) == 0 {
		rs.cursor = -1
		return types.JavaBoolFalse
	}
	rs.cursor = 0
	return types.JavaBoolTrue
}

func resultSetLast(params []interface{}) interface{} {
	rs, errBlk := getResultSetState(params[0])
	if errBlk != nil {
		return errBlk
	}
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if rs.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "ResultSet is closed")
	}
	if len(rs.rows) == 0 {
		rs.cursor = 0
		return types.JavaBoolFalse
	}
	rs.cursor = len(rs.rows) - 1
	return types.JavaBoolTrue
}

func resultSetBeforeFirst(params []interface{}) interface{} {
	rs, errBlk := getResultSetState(params[0])
	if errBlk != nil {
		return errBlk
	}
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if rs.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "ResultSet is closed")
	}
	rs.cursor = -1
	return nil
}

func resultSetAfterLast(params []interface{}) interface{} {
	rs, errBlk := getResultSetState(params[0])
	if errBlk != nil {
		return errBlk
	}
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if rs.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "ResultSet is closed")
	}
	rs.cursor = len(rs.rows)
	return nil
}

func resultSetIsBeforeFirst(params []interface{}) interface{} {
	rs, errBlk := getResultSetState(params[0])
	if errBlk != nil {
		return errBlk
	}
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if rs.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "ResultSet is closed")
	}
	if len(rs.rows) > 0 && rs.cursor < 0 {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func resultSetIsAfterLast(params []interface{}) interface{} {
	rs, errBlk := getResultSetState(params[0])
	if errBlk != nil {
		return errBlk
	}
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if rs.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "ResultSet is closed")
	}
	if len(rs.rows) > 0 && rs.cursor >= len(rs.rows) {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func resultSetIsFirst(params []interface{}) interface{} {
	rs, errBlk := getResultSetState(params[0])
	if errBlk != nil {
		return errBlk
	}
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if rs.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "ResultSet is closed")
	}
	if len(rs.rows) > 0 && rs.cursor == 0 {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func resultSetIsLast(params []interface{}) interface{} {
	rs, errBlk := getResultSetState(params[0])
	if errBlk != nil {
		return errBlk
	}
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if rs.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "ResultSet is closed")
	}
	if len(rs.rows) > 0 && rs.cursor == len(rs.rows)-1 {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func resultSetAbsolute(params []interface{}) interface{} {
	rs, errBlk := getResultSetState(params[0])
	if errBlk != nil {
		return errBlk
	}
	rowNumVal, _ := ghelpers.GetInt64Val(params[1])
	rowNum := int(int32(rowNumVal))
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if rs.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "ResultSet is closed")
	}
	n := len(rs.rows)
	if rowNum == 0 {
		rs.cursor = -1
		return types.JavaBoolFalse
	}
	var target int
	if rowNum > 0 {
		target = rowNum - 1
	} else {
		target = n + rowNum
	}
	if target < 0 {
		rs.cursor = -1
		return types.JavaBoolFalse
	}
	if target >= n {
		rs.cursor = n
		return types.JavaBoolFalse
	}
	rs.cursor = target
	return types.JavaBoolTrue
}

func resultSetRelative(params []interface{}) interface{} {
	rs, errBlk := getResultSetState(params[0])
	if errBlk != nil {
		return errBlk
	}
	deltaVal, _ := ghelpers.GetInt64Val(params[1])
	delta := int(int32(deltaVal))
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if rs.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "ResultSet is closed")
	}
	n := len(rs.rows)
	target := rs.cursor + delta
	if target < 0 {
		rs.cursor = -1
		return types.JavaBoolFalse
	}
	if target >= n {
		rs.cursor = n
		return types.JavaBoolFalse
	}
	rs.cursor = target
	return types.JavaBoolTrue
}

func resultSetGetRow(params []interface{}) interface{} {
	rs, errBlk := getResultSetState(params[0])
	if errBlk != nil {
		return errBlk
	}
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if rs.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "ResultSet is closed")
	}
	if rs.cursor < 0 || rs.cursor >= len(rs.rows) {
		return int64(0)
	}
	return int64(rs.cursor + 1)
}

// ---------------- Lifecycle & Metadata ----------------

func resultSetClose(params []interface{}) interface{} {
	rs, errBlk := getResultSetState(params[0])
	if errBlk != nil {
		return errBlk
	}
	rs.mu.Lock()
	wasClosed := rs.closed
	rs.closed = true
	stmt := rs.stmt
	rs.mu.Unlock()

	if !wasClosed && stmt != nil {
		stmt.mu.Lock()
		shouldClose := stmt.closeOnCompletion
		stmt.mu.Unlock()
		if shouldClose {
			stmt.closeInternal()
		}
	}
	return nil
}

func resultSetIsClosed(params []interface{}) interface{} {
	rs, errBlk := getResultSetState(params[0])
	if errBlk != nil {
		return errBlk
	}
	rs.mu.Lock()
	closed := rs.closed
	rs.mu.Unlock()
	if closed {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func resultSetWasNull(params []interface{}) interface{} {
	rs, errBlk := getResultSetState(params[0])
	if errBlk != nil {
		return errBlk
	}
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if rs.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "ResultSet is closed")
	}
	if rs.wasNull {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func resultSetFindColumn(params []interface{}) interface{} {
	rs, errBlk := getResultSetState(params[0])
	if errBlk != nil {
		return errBlk
	}
	labelObj, ok := params[1].(*object.Object)
	if !ok || object.IsNull(labelObj) {
		return ghelpers.GetGErrBlk(excNames.SQLException, "Column label cannot be null")
	}
	label := object.GoStringFromStringObject(labelObj)
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if rs.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "ResultSet is closed")
	}
	idx, exists := rs.colIndexMap[strings.ToLower(label)]
	if !exists {
		return ghelpers.GetGErrBlk(excNames.SQLException, fmt.Sprintf("Column not found: %s", label))
	}
	return int64(idx + 1)
}

func resultSetGetStatement(params []interface{}) interface{} {
	rs, errBlk := getResultSetState(params[0])
	if errBlk != nil {
		return errBlk
	}
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if rs.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "ResultSet is closed")
	}
	if rs.stmtObj == nil {
		return object.Null
	}
	return rs.stmtObj
}

func resultSetGetType(params []interface{}) interface{} {
	rs, errBlk := getResultSetState(params[0])
	if errBlk != nil {
		return errBlk
	}
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if rs.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "ResultSet is closed")
	}
	return rs.rsType
}

func resultSetGetConcurrency(params []interface{}) interface{} {
	rs, errBlk := getResultSetState(params[0])
	if errBlk != nil {
		return errBlk
	}
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if rs.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "ResultSet is closed")
	}
	return rs.rsConcurrency
}

func resultSetGetHoldability(params []interface{}) interface{} {
	rs, errBlk := getResultSetState(params[0])
	if errBlk != nil {
		return errBlk
	}
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if rs.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "ResultSet is closed")
	}
	return rs.rsHoldability
}

func resultSetGetFetchDirection(params []interface{}) interface{} {
	rs, errBlk := getResultSetState(params[0])
	if errBlk != nil {
		return errBlk
	}
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if rs.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "ResultSet is closed")
	}
	return rs.fetchDirection
}

func resultSetSetFetchDirection(params []interface{}) interface{} {
	rs, errBlk := getResultSetState(params[0])
	if errBlk != nil {
		return errBlk
	}
	d, _ := ghelpers.GetInt64Val(params[1])
	if d != rsFetchForward && d != rsFetchReverse && d != rsFetchUnknown {
		return ghelpers.GetGErrBlk(excNames.SQLException, fmt.Sprintf("Invalid fetch direction: %d", d))
	}
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if rs.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "ResultSet is closed")
	}
	rs.fetchDirection = d
	return nil
}

func resultSetGetFetchSize(params []interface{}) interface{} {
	rs, errBlk := getResultSetState(params[0])
	if errBlk != nil {
		return errBlk
	}
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if rs.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "ResultSet is closed")
	}
	return int64(int32(rs.fetchSize))
}

func resultSetSetFetchSize(params []interface{}) interface{} {
	rs, errBlk := getResultSetState(params[0])
	if errBlk != nil {
		return errBlk
	}
	v, _ := ghelpers.GetInt64Val(params[1])
	if int32(v) < 0 {
		return ghelpers.GetGErrBlk(excNames.SQLException, "fetchSize must be >= 0")
	}
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if rs.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "ResultSet is closed")
	}
	rs.fetchSize = int64(int32(v))
	return nil
}

func resultSetGetWarnings(params []interface{}) interface{} {
	rs, errBlk := getResultSetState(params[0])
	if errBlk != nil {
		return errBlk
	}
	rs.mu.Lock()
	closed := rs.closed
	rs.mu.Unlock()
	if closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "ResultSet is closed")
	}
	return object.Null
}

func resultSetClearWarnings(params []interface{}) interface{} {
	rs, errBlk := getResultSetState(params[0])
	if errBlk != nil {
		return errBlk
	}
	rs.mu.Lock()
	closed := rs.closed
	rs.mu.Unlock()
	if closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "ResultSet is closed")
	}
	return nil
}

func resultSetGetCursorName(params []interface{}) interface{} {
	rs, errBlk := getResultSetState(params[0])
	if errBlk != nil {
		return errBlk
	}
	rs.mu.Lock()
	closed := rs.closed
	rs.mu.Unlock()
	if closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "ResultSet is closed")
	}
	return object.Null
}

// ---------------- Value Retrieval Helpers ----------------

func (rs *sqlResultSetState) valueByIndexLocked(colIdx1 int) (any, interface{}) {
	if rs.closed {
		return nil, ghelpers.GetGErrBlk(excNames.SQLException, "ResultSet is closed")
	}
	if rs.cursor < 0 || rs.cursor >= len(rs.rows) {
		return nil, ghelpers.GetGErrBlk(excNames.SQLException, "ResultSet cursor is not positioned on a valid row")
	}
	if colIdx1 < 1 || colIdx1 > len(rs.columns) {
		return nil, ghelpers.GetGErrBlk(excNames.SQLException, fmt.Sprintf("Column index out of bounds: %d", colIdx1))
	}
	row := rs.rows[rs.cursor]
	var v any
	if colIdx1-1 < len(row) {
		v = row[colIdx1-1]
	}
	rs.wasNull = v == nil
	return v, nil
}

func (rs *sqlResultSetState) valueByLabelLocked(label string) (any, interface{}) {
	if rs.closed {
		return nil, ghelpers.GetGErrBlk(excNames.SQLException, "ResultSet is closed")
	}
	idx, exists := rs.colIndexMap[strings.ToLower(label)]
	if !exists {
		return nil, ghelpers.GetGErrBlk(excNames.SQLException, fmt.Sprintf("Column not found: %s", label))
	}
	return rs.valueByIndexLocked(idx + 1)
}

func rsFetchByIdx(params []interface{}) (any, interface{}) {
	rs, errBlk := getResultSetState(params[0])
	if errBlk != nil {
		return nil, errBlk
	}
	colIdx, _ := ghelpers.GetInt64Val(params[1])
	rs.mu.Lock()
	defer rs.mu.Unlock()
	return rs.valueByIndexLocked(int(int32(colIdx)))
}

func rsFetchByLabel(params []interface{}) (any, interface{}) {
	rs, errBlk := getResultSetState(params[0])
	if errBlk != nil {
		return nil, errBlk
	}
	labelObj, ok := params[1].(*object.Object)
	if !ok || object.IsNull(labelObj) {
		return nil, ghelpers.GetGErrBlk(excNames.SQLException, "Column label cannot be null")
	}
	label := object.GoStringFromStringObject(labelObj)
	rs.mu.Lock()
	defer rs.mu.Unlock()
	return rs.valueByLabelLocked(label)
}

func convertToStringResult(v any) interface{} {
	if v == nil {
		return object.Null
	}
	return object.StringObjectFromGoString(valueToString(v))
}

func convertToBooleanResult(v any) interface{} {
	if v == nil {
		return types.JavaBoolFalse
	}
	if isTruthy(v) {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func convertToByteResult(v any) interface{} {
	if v == nil {
		return int64(0)
	}
	iv, ok := toInt64(v)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.SQLException, fmt.Sprintf("Cannot convert value '%v' to byte", v))
	}
	return int64(int8(iv))
}

func convertToShortResult(v any) interface{} {
	if v == nil {
		return int64(0)
	}
	iv, ok := toInt64(v)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.SQLException, fmt.Sprintf("Cannot convert value '%v' to short", v))
	}
	return int64(int16(iv))
}

func convertToIntResult(v any) interface{} {
	if v == nil {
		return int64(0)
	}
	iv, ok := toInt64(v)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.SQLException, fmt.Sprintf("Cannot convert value '%v' to int", v))
	}
	return int64(int32(iv))
}

func convertToLongResult(v any) interface{} {
	if v == nil {
		return int64(0)
	}
	iv, ok := toInt64(v)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.SQLException, fmt.Sprintf("Cannot convert value '%v' to long", v))
	}
	return iv
}

func convertToFloatResult(v any) interface{} {
	if v == nil {
		return float64(0)
	}
	fv, ok := toFloat64(v)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.SQLException, fmt.Sprintf("Cannot convert value '%v' to float", v))
	}
	return float64(float32(fv))
}

func convertToDoubleResult(v any) interface{} {
	if v == nil {
		return float64(0)
	}
	fv, ok := toFloat64(v)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.SQLException, fmt.Sprintf("Cannot convert value '%v' to double", v))
	}
	return fv
}

func convertToBytesResult(v any) interface{} {
	if v == nil {
		return object.Null
	}
	var raw []byte
	if b, ok := v.([]byte); ok {
		raw = b
	} else {
		raw = []byte(valueToString(v))
	}
	arr := object.Make1DimArray(object.T_BYTE, int64(len(raw)))
	jba := object.JavaByteArrayFromGoByteArray(raw)
	arr.FieldTable["value"] = object.Field{Ftype: types.JavaByteArray, Fvalue: jba}
	return arr
}

func convertToBigDecimalResult(v any) interface{} {
	if v == nil {
		return object.Null
	}
	var numStr string
	switch x := v.(type) {
	case int64:
		numStr = strconv.FormatInt(x, 10)
	case float64:
		numStr = strconv.FormatFloat(x, 'f', -1, 64)
	case string:
		numStr = strings.TrimSpace(x)
	case bool:
		if x {
			numStr = "1"
		} else {
			numStr = "0"
		}
	default:
		numStr = valueToString(v)
	}
	bdClass := types.ClassNameBigDecimal
	bdObj := object.MakeEmptyObjectWithClassName(&bdClass)
	res := javaMath.BigdecimalInitString([]interface{}{bdObj, object.StringObjectFromGoString(numStr)})
	if _, isErr := res.(*ghelpers.GErrBlk); isErr {
		return ghelpers.GetGErrBlk(excNames.SQLException, fmt.Sprintf("Cannot convert value '%v' to BigDecimal", v))
	}
	return bdObj
}

func convertToObjectResult(v any) interface{} {
	if v == nil {
		return object.Null
	}
	switch x := v.(type) {
	case string:
		return object.StringObjectFromGoString(x)
	case int64:
		if x >= -2147483648 && x <= 2147483647 {
			return object.MakePrimitiveObject("java/lang/Integer", types.Int, x)
		}
		return object.MakePrimitiveObject("java/lang/Long", types.Long, x)
	case float64:
		return object.MakePrimitiveObject("java/lang/Double", types.Double, x)
	case bool:
		bv := types.JavaBoolFalse
		if x {
			bv = types.JavaBoolTrue
		}
		return object.MakePrimitiveObject("java/lang/Boolean", types.Bool, bv)
	case []byte:
		return convertToBytesResult(x)
	default:
		return object.StringObjectFromGoString(valueToString(v))
	}
}

// ---------------- Getters by Index ----------------

func resultSetGetStringByIdx(params []interface{}) interface{} {
	v, errBlk := rsFetchByIdx(params)
	if errBlk != nil {
		return errBlk
	}
	return convertToStringResult(v)
}

func resultSetGetBooleanByIdx(params []interface{}) interface{} {
	v, errBlk := rsFetchByIdx(params)
	if errBlk != nil {
		return errBlk
	}
	return convertToBooleanResult(v)
}

func resultSetGetByteByIdx(params []interface{}) interface{} {
	v, errBlk := rsFetchByIdx(params)
	if errBlk != nil {
		return errBlk
	}
	return convertToByteResult(v)
}

func resultSetGetShortByIdx(params []interface{}) interface{} {
	v, errBlk := rsFetchByIdx(params)
	if errBlk != nil {
		return errBlk
	}
	return convertToShortResult(v)
}

func resultSetGetIntByIdx(params []interface{}) interface{} {
	v, errBlk := rsFetchByIdx(params)
	if errBlk != nil {
		return errBlk
	}
	return convertToIntResult(v)
}

func resultSetGetLongByIdx(params []interface{}) interface{} {
	v, errBlk := rsFetchByIdx(params)
	if errBlk != nil {
		return errBlk
	}
	return convertToLongResult(v)
}

func resultSetGetFloatByIdx(params []interface{}) interface{} {
	v, errBlk := rsFetchByIdx(params)
	if errBlk != nil {
		return errBlk
	}
	return convertToFloatResult(v)
}

func resultSetGetDoubleByIdx(params []interface{}) interface{} {
	v, errBlk := rsFetchByIdx(params)
	if errBlk != nil {
		return errBlk
	}
	return convertToDoubleResult(v)
}

func resultSetGetBytesByIdx(params []interface{}) interface{} {
	v, errBlk := rsFetchByIdx(params)
	if errBlk != nil {
		return errBlk
	}
	return convertToBytesResult(v)
}

func resultSetGetBigDecimalByIdx(params []interface{}) interface{} {
	v, errBlk := rsFetchByIdx(params)
	if errBlk != nil {
		return errBlk
	}
	return convertToBigDecimalResult(v)
}

func resultSetGetObjectByIdx(params []interface{}) interface{} {
	v, errBlk := rsFetchByIdx(params)
	if errBlk != nil {
		return errBlk
	}
	return convertToObjectResult(v)
}

// ---------------- Getters by Label ----------------

func resultSetGetStringByLabel(params []interface{}) interface{} {
	v, errBlk := rsFetchByLabel(params)
	if errBlk != nil {
		return errBlk
	}
	return convertToStringResult(v)
}

func resultSetGetBooleanByLabel(params []interface{}) interface{} {
	v, errBlk := rsFetchByLabel(params)
	if errBlk != nil {
		return errBlk
	}
	return convertToBooleanResult(v)
}

func resultSetGetByteByLabel(params []interface{}) interface{} {
	v, errBlk := rsFetchByLabel(params)
	if errBlk != nil {
		return errBlk
	}
	return convertToByteResult(v)
}

func resultSetGetShortByLabel(params []interface{}) interface{} {
	v, errBlk := rsFetchByLabel(params)
	if errBlk != nil {
		return errBlk
	}
	return convertToShortResult(v)
}

func resultSetGetIntByLabel(params []interface{}) interface{} {
	v, errBlk := rsFetchByLabel(params)
	if errBlk != nil {
		return errBlk
	}
	return convertToIntResult(v)
}

func resultSetGetLongByLabel(params []interface{}) interface{} {
	v, errBlk := rsFetchByLabel(params)
	if errBlk != nil {
		return errBlk
	}
	return convertToLongResult(v)
}

func resultSetGetFloatByLabel(params []interface{}) interface{} {
	v, errBlk := rsFetchByLabel(params)
	if errBlk != nil {
		return errBlk
	}
	return convertToFloatResult(v)
}

func resultSetGetDoubleByLabel(params []interface{}) interface{} {
	v, errBlk := rsFetchByLabel(params)
	if errBlk != nil {
		return errBlk
	}
	return convertToDoubleResult(v)
}

func resultSetGetBytesByLabel(params []interface{}) interface{} {
	v, errBlk := rsFetchByLabel(params)
	if errBlk != nil {
		return errBlk
	}
	return convertToBytesResult(v)
}

func resultSetGetBigDecimalByLabel(params []interface{}) interface{} {
	v, errBlk := rsFetchByLabel(params)
	if errBlk != nil {
		return errBlk
	}
	return convertToBigDecimalResult(v)
}

func resultSetGetObjectByLabel(params []interface{}) interface{} {
	v, errBlk := rsFetchByLabel(params)
	if errBlk != nil {
		return errBlk
	}
	return convertToObjectResult(v)
}

func resultSetToString(params []interface{}) interface{} {
	rs, errBlk := getResultSetState(params[0])
	if errBlk != nil {
		return errBlk
	}
	rs.mu.Lock()
	s := fmt.Sprintf("java.sql.ResultSet[rows=%d, cursor=%d, closed=%v]", len(rs.rows), rs.cursor, rs.closed)
	rs.mu.Unlock()
	return object.StringObjectFromGoString(s)
}
