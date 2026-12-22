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
	"jacobin/src/object"
	"jacobin/src/statics"
	"jacobin/src/types"
	"strings"
	"sync"
)

var statementClassName = "java/sql/Statement"

const (
	stmtCloseCurrentResult int64 = 1
	stmtKeepCurrentResult  int64 = 2
	stmtCloseAllResults    int64 = 3
	stmtSuccessNoInfo      int64 = -2
	stmtExecuteFailed      int64 = -3
	stmtReturnGeneratedKey int64 = 1
	stmtNoGeneratedKeys    int64 = 2
)

const stmtStateField = "sqlStmtState"

type sqlStatementState struct {
	mu                sync.Mutex
	connObj           *object.Object
	conn              *sqlConnectionState
	closed            bool
	closeOnCompletion bool
	poolable          bool
	maxRows           int64
	maxFieldSize      int64
	queryTimeout      int64
	fetchDirection    int64
	fetchSize         int64
	rsType            int64
	rsConcurrency     int64
	rsHoldability     int64
	currentRS         *object.Object
	currentRSState    *sqlResultSetState
	updateCount       int64
	lastInsertID      int64
	hasGeneratedKey   bool
	batch             []string
}

func newStatementObject(connObj *object.Object, conn *sqlConnectionState, rsType, rsConcur, rsHold int64) (*object.Object, *sqlStatementState) {
	st := &sqlStatementState{
		connObj:        connObj,
		conn:           conn,
		closed:         false,
		fetchDirection: rsFetchForward,
		rsType:         rsType,
		rsConcurrency:  rsConcur,
		rsHoldability:  rsHold,
		currentRS:      object.Null,
		updateCount:    -1,
	}
	obj := object.MakeEmptyObjectWithClassName(&statementClassName)
	obj.FieldTable[stmtStateField] = object.Field{Ftype: types.Ref, Fvalue: st}
	return obj, st
}

func (st *sqlStatementState) closeInternal() {
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return
	}
	if st.currentRSState != nil {
		st.currentRSState.closeInternal()
		st.currentRSState = nil
	}
	st.currentRS = object.Null
	st.batch = nil
	st.closed = true
}

func getStatementState(param interface{}) (*sqlStatementState, interface{}) {
	obj, ok := param.(*object.Object)
	if !ok || object.IsNull(obj) {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, "Statement: object is null")
	}
	obj.ThMutex.RLock()
	fld, exists := obj.FieldTable[stmtStateField]
	obj.ThMutex.RUnlock()
	if !exists {
		return nil, ghelpers.GetGErrBlk(excNames.SQLException, "Statement: invalid statement state")
	}
	st, ok := fld.Fvalue.(*sqlStatementState)
	if !ok || st == nil {
		return nil, ghelpers.GetGErrBlk(excNames.SQLException, "Statement: invalid statement state")
	}
	return st, nil
}

func statementClinit([]interface{}) interface{} {
	_ = statics.AddStatic("java/sql/Statement.CLOSE_CURRENT_RESULT", statics.Static{Type: types.Int, Value: stmtCloseCurrentResult})
	_ = statics.AddStatic("java/sql/Statement.KEEP_CURRENT_RESULT", statics.Static{Type: types.Int, Value: stmtKeepCurrentResult})
	_ = statics.AddStatic("java/sql/Statement.CLOSE_ALL_RESULTS", statics.Static{Type: types.Int, Value: stmtCloseAllResults})
	_ = statics.AddStatic("java/sql/Statement.SUCCESS_NO_INFO", statics.Static{Type: types.Int, Value: stmtSuccessNoInfo})
	_ = statics.AddStatic("java/sql/Statement.EXECUTE_FAILED", statics.Static{Type: types.Int, Value: stmtExecuteFailed})
	_ = statics.AddStatic("java/sql/Statement.RETURN_GENERATED_KEYS", statics.Static{Type: types.Int, Value: stmtReturnGeneratedKey})
	_ = statics.AddStatic("java/sql/Statement.NO_GENERATED_KEYS", statics.Static{Type: types.Int, Value: stmtNoGeneratedKeys})
	return nil
}

// Load_Sql_Statement registers java.sql.Statement methods.
func Load_Sql_Statement() {
	ghelpers.MethodSignatures["java/sql/Statement.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: statementClinit}

	ghelpers.MethodSignatures["java/sql/Statement.executeQuery(Ljava/lang/String;)Ljava/sql/ResultSet;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: statementExecuteQuery}

	ghelpers.MethodSignatures["java/sql/Statement.executeUpdate(Ljava/lang/String;)I"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: statementExecuteUpdate}

	ghelpers.MethodSignatures["java/sql/Statement.executeUpdate(Ljava/lang/String;I)I"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: statementExecuteUpdate}

	ghelpers.MethodSignatures["java/sql/Statement.executeUpdate(Ljava/lang/String;[I)I"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: statementExecuteUpdate}

	ghelpers.MethodSignatures["java/sql/Statement.executeUpdate(Ljava/lang/String;[Ljava/lang/String;)I"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: statementExecuteUpdate}

	ghelpers.MethodSignatures["java/sql/Statement.executeLargeUpdate(Ljava/lang/String;)J"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: statementExecuteLargeUpdate}

	ghelpers.MethodSignatures["java/sql/Statement.executeLargeUpdate(Ljava/lang/String;I)J"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: statementExecuteLargeUpdate}

	ghelpers.MethodSignatures["java/sql/Statement.executeLargeUpdate(Ljava/lang/String;[I)J"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: statementExecuteLargeUpdate}

	ghelpers.MethodSignatures["java/sql/Statement.executeLargeUpdate(Ljava/lang/String;[Ljava/lang/String;)J"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: statementExecuteLargeUpdate}

	ghelpers.MethodSignatures["java/sql/Statement.execute(Ljava/lang/String;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: statementExecute}

	ghelpers.MethodSignatures["java/sql/Statement.execute(Ljava/lang/String;I)Z"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: statementExecute}

	ghelpers.MethodSignatures["java/sql/Statement.execute(Ljava/lang/String;[I)Z"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: statementExecute}

	ghelpers.MethodSignatures["java/sql/Statement.execute(Ljava/lang/String;[Ljava/lang/String;)Z"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: statementExecute}

	ghelpers.MethodSignatures["java/sql/Statement.getResultSet()Ljava/sql/ResultSet;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: statementGetResultSet}

	ghelpers.MethodSignatures["java/sql/Statement.getUpdateCount()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: statementGetUpdateCount}

	ghelpers.MethodSignatures["java/sql/Statement.getLargeUpdateCount()J"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: statementGetLargeUpdateCount}

	ghelpers.MethodSignatures["java/sql/Statement.getMoreResults()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: statementGetMoreResults}

	ghelpers.MethodSignatures["java/sql/Statement.getMoreResults(I)Z"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: statementGetMoreResults}

	ghelpers.MethodSignatures["java/sql/Statement.getGeneratedKeys()Ljava/sql/ResultSet;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: statementGetGeneratedKeys}

	ghelpers.MethodSignatures["java/sql/Statement.addBatch(Ljava/lang/String;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: statementAddBatch}

	ghelpers.MethodSignatures["java/sql/Statement.clearBatch()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: statementClearBatch}

	ghelpers.MethodSignatures["java/sql/Statement.executeBatch()[I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: statementExecuteBatch}

	ghelpers.MethodSignatures["java/sql/Statement.executeLargeBatch()[J"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: statementExecuteLargeBatch}

	ghelpers.MethodSignatures["java/sql/Statement.close()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: statementClose}

	ghelpers.MethodSignatures["java/sql/Statement.isClosed()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: statementIsClosed}

	ghelpers.MethodSignatures["java/sql/Statement.getConnection()Ljava/sql/Connection;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: statementGetConnection}

	ghelpers.MethodSignatures["java/sql/Statement.getMaxRows()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: statementGetMaxRows}

	ghelpers.MethodSignatures["java/sql/Statement.setMaxRows(I)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: statementSetMaxRows}

	ghelpers.MethodSignatures["java/sql/Statement.getLargeMaxRows()J"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: statementGetLargeMaxRows}

	ghelpers.MethodSignatures["java/sql/Statement.setLargeMaxRows(J)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: statementSetLargeMaxRows}

	ghelpers.MethodSignatures["java/sql/Statement.getMaxFieldSize()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: statementGetMaxFieldSize}

	ghelpers.MethodSignatures["java/sql/Statement.setMaxFieldSize(I)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: statementSetMaxFieldSize}

	ghelpers.MethodSignatures["java/sql/Statement.getQueryTimeout()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: statementGetQueryTimeout}

	ghelpers.MethodSignatures["java/sql/Statement.setQueryTimeout(I)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: statementSetQueryTimeout}

	ghelpers.MethodSignatures["java/sql/Statement.setEscapeProcessing(Z)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: statementCheckOpenNoop}

	ghelpers.MethodSignatures["java/sql/Statement.cancel()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: statementCheckOpenNoop}

	ghelpers.MethodSignatures["java/sql/Statement.getWarnings()Ljava/sql/SQLWarning;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: statementGetWarnings}

	ghelpers.MethodSignatures["java/sql/Statement.clearWarnings()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: statementCheckOpenNoop}

	ghelpers.MethodSignatures["java/sql/Statement.setCursorName(Ljava/lang/String;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: statementCheckOpenNoop}

	ghelpers.MethodSignatures["java/sql/Statement.getFetchDirection()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: statementGetFetchDirection}

	ghelpers.MethodSignatures["java/sql/Statement.setFetchDirection(I)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: statementSetFetchDirection}

	ghelpers.MethodSignatures["java/sql/Statement.getFetchSize()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: statementGetFetchSize}

	ghelpers.MethodSignatures["java/sql/Statement.setFetchSize(I)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: statementSetFetchSize}

	ghelpers.MethodSignatures["java/sql/Statement.getResultSetConcurrency()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: statementGetResultSetConcurrency}

	ghelpers.MethodSignatures["java/sql/Statement.getResultSetType()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: statementGetResultSetType}

	ghelpers.MethodSignatures["java/sql/Statement.getResultSetHoldability()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: statementGetResultSetHoldability}

	ghelpers.MethodSignatures["java/sql/Statement.isPoolable()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: statementIsPoolable}

	ghelpers.MethodSignatures["java/sql/Statement.setPoolable(Z)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: statementSetPoolable}

	ghelpers.MethodSignatures["java/sql/Statement.closeOnCompletion()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: statementCloseOnCompletion}

	ghelpers.MethodSignatures["java/sql/Statement.isCloseOnCompletion()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: statementIsCloseOnCompletion}

	ghelpers.MethodSignatures["java/sql/Statement.enquoteLiteral(Ljava/lang/String;)Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: statementEnquoteLiteral}

	ghelpers.MethodSignatures["java/sql/Statement.enquoteIdentifier(Ljava/lang/String;Z)Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: statementEnquoteIdentifier}

	ghelpers.MethodSignatures["java/sql/Statement.isSimpleIdentifier(Ljava/lang/String;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: statementIsSimpleIdentifier}

	ghelpers.MethodSignatures["java/sql/Statement.enquoteNCharLiteral(Ljava/lang/String;)Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: statementEnquoteNCharLiteral}

	ghelpers.MethodSignatures["java/sql/Statement.isWrapperFor(Ljava/lang/Class;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: sqlIsWrapperFor}

	ghelpers.MethodSignatures["java/sql/Statement.unwrap(Ljava/lang/Class;)Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: sqlUnwrap}

	ghelpers.MethodSignatures["java/sql/Statement.toString()Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: statementToString}
}

func (st *sqlStatementState) checkOpenLocked() interface{} {
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "Statement is closed")
	}
	if st.conn == nil || st.conn.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "Connection is closed")
	}
	return nil
}

func statementExecuteQuery(params []interface{}) interface{} {
	st, errBlk := getStatementState(params[0])
	if errBlk != nil {
		return errBlk
	}
	stmtObj := params[0].(*object.Object)
	sqlObj, ok := params[1].(*object.Object)
	if !ok || object.IsNull(sqlObj) {
		return ghelpers.GetGErrBlk(excNames.SQLException, "SQL query cannot be null")
	}
	sqlText := object.GoStringFromStringObject(sqlObj)

	st.mu.Lock()
	defer st.mu.Unlock()
	if errBlk := st.checkOpenLocked(); errBlk != nil {
		return errBlk
	}
	if st.currentRSState != nil {
		st.currentRSState.closeInternal()
		st.currentRSState = nil
		st.currentRS = object.Null
	}

	res, err := st.conn.tx.executeSQL(sqlText, st.maxRows)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.SQLException, err.Error())
	}
	if !res.isResultSet {
		return ghelpers.GetGErrBlk(excNames.SQLException, "Statement.executeQuery: SQL statement did not return a ResultSet")
	}
	rsObj, rsState := newResultSetObject(stmtObj, st, res.columns, res.rows)
	st.currentRS = rsObj
	st.currentRSState = rsState
	st.updateCount = -1
	return rsObj
}

func statementExecuteUpdateInternal(params []interface{}) (int64, interface{}) {
	st, errBlk := getStatementState(params[0])
	if errBlk != nil {
		return 0, errBlk
	}
	sqlObj, ok := params[1].(*object.Object)
	if !ok || object.IsNull(sqlObj) {
		return 0, ghelpers.GetGErrBlk(excNames.SQLException, "SQL statement cannot be null")
	}
	sqlText := object.GoStringFromStringObject(sqlObj)

	st.mu.Lock()
	defer st.mu.Unlock()
	if errBlk := st.checkOpenLocked(); errBlk != nil {
		return 0, errBlk
	}
	if st.currentRSState != nil {
		st.currentRSState.closeInternal()
		st.currentRSState = nil
		st.currentRS = object.Null
	}

	res, err := st.conn.tx.executeSQL(sqlText, st.maxRows)
	if err != nil {
		return 0, ghelpers.GetGErrBlk(excNames.SQLException, err.Error())
	}
	if res.isResultSet {
		return 0, ghelpers.GetGErrBlk(excNames.SQLException, "Statement.executeUpdate: SQL statement returned a ResultSet")
	}
	st.updateCount = res.updateCount
	if res.lastInsertID > 0 {
		st.lastInsertID = res.lastInsertID
		st.hasGeneratedKey = true
	} else {
		st.hasGeneratedKey = false
	}
	return res.updateCount, nil
}

func statementExecuteUpdate(params []interface{}) interface{} {
	cnt, errBlk := statementExecuteUpdateInternal(params)
	if errBlk != nil {
		return errBlk
	}
	return int64(int32(cnt))
}

func statementExecuteLargeUpdate(params []interface{}) interface{} {
	cnt, errBlk := statementExecuteUpdateInternal(params)
	if errBlk != nil {
		return errBlk
	}
	return cnt
}

func statementExecute(params []interface{}) interface{} {
	st, errBlk := getStatementState(params[0])
	if errBlk != nil {
		return errBlk
	}
	stmtObj := params[0].(*object.Object)
	sqlObj, ok := params[1].(*object.Object)
	if !ok || object.IsNull(sqlObj) {
		return ghelpers.GetGErrBlk(excNames.SQLException, "SQL statement cannot be null")
	}
	sqlText := object.GoStringFromStringObject(sqlObj)

	st.mu.Lock()
	defer st.mu.Unlock()
	if errBlk := st.checkOpenLocked(); errBlk != nil {
		return errBlk
	}
	if st.currentRSState != nil {
		st.currentRSState.closeInternal()
		st.currentRSState = nil
		st.currentRS = object.Null
	}

	res, err := st.conn.tx.executeSQL(sqlText, st.maxRows)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.SQLException, err.Error())
	}
	if res.isResultSet {
		rsObj, rsState := newResultSetObject(stmtObj, st, res.columns, res.rows)
		st.currentRS = rsObj
		st.currentRSState = rsState
		st.updateCount = -1
		return types.JavaBoolTrue
	}
	st.currentRS = object.Null
	st.currentRSState = nil
	st.updateCount = res.updateCount
	if res.lastInsertID > 0 {
		st.lastInsertID = res.lastInsertID
		st.hasGeneratedKey = true
	} else {
		st.hasGeneratedKey = false
	}
	return types.JavaBoolFalse
}

func statementGetResultSet(params []interface{}) interface{} {
	st, errBlk := getStatementState(params[0])
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if errBlk := st.checkOpenLocked(); errBlk != nil {
		return errBlk
	}
	if st.currentRS == nil {
		return object.Null
	}
	return st.currentRS
}

func statementGetUpdateCount(params []interface{}) interface{} {
	st, errBlk := getStatementState(params[0])
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if errBlk := st.checkOpenLocked(); errBlk != nil {
		return errBlk
	}
	return int64(int32(st.updateCount))
}

func statementGetLargeUpdateCount(params []interface{}) interface{} {
	st, errBlk := getStatementState(params[0])
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if errBlk := st.checkOpenLocked(); errBlk != nil {
		return errBlk
	}
	return st.updateCount
}

func statementGetMoreResults(params []interface{}) interface{} {
	st, errBlk := getStatementState(params[0])
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if errBlk := st.checkOpenLocked(); errBlk != nil {
		return errBlk
	}
	if st.currentRSState != nil {
		st.currentRSState.closeInternal()
		st.currentRSState = nil
		st.currentRS = object.Null
	}
	st.updateCount = -1
	return types.JavaBoolFalse
}

func statementGetGeneratedKeys(params []interface{}) interface{} {
	st, errBlk := getStatementState(params[0])
	if errBlk != nil {
		return errBlk
	}
	stmtObj := params[0].(*object.Object)
	st.mu.Lock()
	defer st.mu.Unlock()
	if errBlk := st.checkOpenLocked(); errBlk != nil {
		return errBlk
	}
	cols := []string{"GENERATED_KEY"}
	var rows [][]any
	if st.hasGeneratedKey {
		rows = [][]any{{st.lastInsertID}}
	}
	rsObj, _ := newResultSetObject(stmtObj, st, cols, rows)
	return rsObj
}

func statementAddBatch(params []interface{}) interface{} {
	st, errBlk := getStatementState(params[0])
	if errBlk != nil {
		return errBlk
	}
	sqlObj, ok := params[1].(*object.Object)
	if !ok || object.IsNull(sqlObj) {
		return ghelpers.GetGErrBlk(excNames.SQLException, "Statement.addBatch: SQL cannot be null")
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if errBlk := st.checkOpenLocked(); errBlk != nil {
		return errBlk
	}
	st.batch = append(st.batch, object.GoStringFromStringObject(sqlObj))
	return nil
}

func statementClearBatch(params []interface{}) interface{} {
	st, errBlk := getStatementState(params[0])
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if errBlk := st.checkOpenLocked(); errBlk != nil {
		return errBlk
	}
	st.batch = nil
	return nil
}

func statementExecuteBatchInternal(params []interface{}) ([]int64, interface{}) {
	st, errBlk := getStatementState(params[0])
	if errBlk != nil {
		return nil, errBlk
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if errBlk := st.checkOpenLocked(); errBlk != nil {
		return nil, errBlk
	}
	cmds := st.batch
	st.batch = nil
	counts := make([]int64, len(cmds))
	for i, cmd := range cmds {
		res, err := st.conn.tx.executeSQL(cmd, st.maxRows)
		if err != nil {
			return nil, ghelpers.GetGErrBlk(excNames.SQLException, err.Error())
		}
		if res.isResultSet {
			return nil, ghelpers.GetGErrBlk(excNames.SQLException, "Batch command returned a ResultSet")
		}
		counts[i] = res.updateCount
	}
	return counts, nil
}

func statementExecuteBatch(params []interface{}) interface{} {
	counts, errBlk := statementExecuteBatchInternal(params)
	if errBlk != nil {
		return errBlk
	}
	arr := object.Make1DimArray(object.T_INT, int64(len(counts)))
	slice := arr.FieldTable["value"].Fvalue.([]int64)
	for i, c := range counts {
		slice[i] = int64(int32(c))
	}
	return arr
}

func statementExecuteLargeBatch(params []interface{}) interface{} {
	counts, errBlk := statementExecuteBatchInternal(params)
	if errBlk != nil {
		return errBlk
	}
	arr := object.Make1DimArray(object.T_LONG, int64(len(counts)))
	slice := arr.FieldTable["value"].Fvalue.([]int64)
	copy(slice, counts)
	return arr
}

func statementClose(params []interface{}) interface{} {
	st, errBlk := getStatementState(params[0])
	if errBlk != nil {
		return errBlk
	}
	st.closeInternal()
	return nil
}

func statementIsClosed(params []interface{}) interface{} {
	st, errBlk := getStatementState(params[0])
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	closed := st.closed
	st.mu.Unlock()
	if closed {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func statementGetConnection(params []interface{}) interface{} {
	st, errBlk := getStatementState(params[0])
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if errBlk := st.checkOpenLocked(); errBlk != nil {
		return errBlk
	}
	return st.connObj
}

func statementGetMaxRows(params []interface{}) interface{} {
	st, errBlk := getStatementState(params[0])
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if errBlk := st.checkOpenLocked(); errBlk != nil {
		return errBlk
	}
	return int64(int32(st.maxRows))
}

func statementSetMaxRows(params []interface{}) interface{} {
	st, errBlk := getStatementState(params[0])
	if errBlk != nil {
		return errBlk
	}
	v, _ := ghelpers.GetInt64Val(params[1])
	if int32(v) < 0 {
		return ghelpers.GetGErrBlk(excNames.SQLException, "maxRows must be >= 0")
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if errBlk := st.checkOpenLocked(); errBlk != nil {
		return errBlk
	}
	st.maxRows = int64(int32(v))
	return nil
}

func statementGetLargeMaxRows(params []interface{}) interface{} {
	st, errBlk := getStatementState(params[0])
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if errBlk := st.checkOpenLocked(); errBlk != nil {
		return errBlk
	}
	return st.maxRows
}

func statementSetLargeMaxRows(params []interface{}) interface{} {
	st, errBlk := getStatementState(params[0])
	if errBlk != nil {
		return errBlk
	}
	v, _ := ghelpers.GetInt64Val(params[1])
	if v < 0 {
		return ghelpers.GetGErrBlk(excNames.SQLException, "maxRows must be >= 0")
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if errBlk := st.checkOpenLocked(); errBlk != nil {
		return errBlk
	}
	st.maxRows = v
	return nil
}

func statementGetMaxFieldSize(params []interface{}) interface{} {
	st, errBlk := getStatementState(params[0])
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if errBlk := st.checkOpenLocked(); errBlk != nil {
		return errBlk
	}
	return int64(int32(st.maxFieldSize))
}

func statementSetMaxFieldSize(params []interface{}) interface{} {
	st, errBlk := getStatementState(params[0])
	if errBlk != nil {
		return errBlk
	}
	v, _ := ghelpers.GetInt64Val(params[1])
	if int32(v) < 0 {
		return ghelpers.GetGErrBlk(excNames.SQLException, "maxFieldSize must be >= 0")
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if errBlk := st.checkOpenLocked(); errBlk != nil {
		return errBlk
	}
	st.maxFieldSize = int64(int32(v))
	return nil
}

func statementGetQueryTimeout(params []interface{}) interface{} {
	st, errBlk := getStatementState(params[0])
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if errBlk := st.checkOpenLocked(); errBlk != nil {
		return errBlk
	}
	return int64(int32(st.queryTimeout))
}

func statementSetQueryTimeout(params []interface{}) interface{} {
	st, errBlk := getStatementState(params[0])
	if errBlk != nil {
		return errBlk
	}
	v, _ := ghelpers.GetInt64Val(params[1])
	if int32(v) < 0 {
		return ghelpers.GetGErrBlk(excNames.SQLException, "queryTimeout must be >= 0")
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if errBlk := st.checkOpenLocked(); errBlk != nil {
		return errBlk
	}
	st.queryTimeout = int64(int32(v))
	return nil
}

func statementCheckOpenNoop(params []interface{}) interface{} {
	st, errBlk := getStatementState(params[0])
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.checkOpenLocked()
}

func statementGetWarnings(params []interface{}) interface{} {
	if errBlk := statementCheckOpenNoop(params); errBlk != nil {
		return errBlk
	}
	return object.Null
}

func statementGetFetchDirection(params []interface{}) interface{} {
	st, errBlk := getStatementState(params[0])
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if errBlk := st.checkOpenLocked(); errBlk != nil {
		return errBlk
	}
	return st.fetchDirection
}

func statementSetFetchDirection(params []interface{}) interface{} {
	st, errBlk := getStatementState(params[0])
	if errBlk != nil {
		return errBlk
	}
	d, _ := ghelpers.GetInt64Val(params[1])
	if d != rsFetchForward && d != rsFetchReverse && d != rsFetchUnknown {
		return ghelpers.GetGErrBlk(excNames.SQLException, fmt.Sprintf("Invalid fetch direction: %d", d))
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if errBlk := st.checkOpenLocked(); errBlk != nil {
		return errBlk
	}
	st.fetchDirection = d
	return nil
}

func statementGetFetchSize(params []interface{}) interface{} {
	st, errBlk := getStatementState(params[0])
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if errBlk := st.checkOpenLocked(); errBlk != nil {
		return errBlk
	}
	return int64(int32(st.fetchSize))
}

func statementSetFetchSize(params []interface{}) interface{} {
	st, errBlk := getStatementState(params[0])
	if errBlk != nil {
		return errBlk
	}
	v, _ := ghelpers.GetInt64Val(params[1])
	if int32(v) < 0 {
		return ghelpers.GetGErrBlk(excNames.SQLException, "fetchSize must be >= 0")
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if errBlk := st.checkOpenLocked(); errBlk != nil {
		return errBlk
	}
	st.fetchSize = int64(int32(v))
	return nil
}

func statementGetResultSetConcurrency(params []interface{}) interface{} {
	st, errBlk := getStatementState(params[0])
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if errBlk := st.checkOpenLocked(); errBlk != nil {
		return errBlk
	}
	return st.rsConcurrency
}

func statementGetResultSetType(params []interface{}) interface{} {
	st, errBlk := getStatementState(params[0])
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if errBlk := st.checkOpenLocked(); errBlk != nil {
		return errBlk
	}
	return st.rsType
}

func statementGetResultSetHoldability(params []interface{}) interface{} {
	st, errBlk := getStatementState(params[0])
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if errBlk := st.checkOpenLocked(); errBlk != nil {
		return errBlk
	}
	return st.rsHoldability
}

func statementIsPoolable(params []interface{}) interface{} {
	st, errBlk := getStatementState(params[0])
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if errBlk := st.checkOpenLocked(); errBlk != nil {
		return errBlk
	}
	if st.poolable {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func statementSetPoolable(params []interface{}) interface{} {
	st, errBlk := getStatementState(params[0])
	if errBlk != nil {
		return errBlk
	}
	v, _ := ghelpers.GetInt64Val(params[1])
	st.mu.Lock()
	defer st.mu.Unlock()
	if errBlk := st.checkOpenLocked(); errBlk != nil {
		return errBlk
	}
	st.poolable = v != 0
	return nil
}

func statementCloseOnCompletion(params []interface{}) interface{} {
	st, errBlk := getStatementState(params[0])
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if errBlk := st.checkOpenLocked(); errBlk != nil {
		return errBlk
	}
	st.closeOnCompletion = true
	return nil
}

func statementIsCloseOnCompletion(params []interface{}) interface{} {
	st, errBlk := getStatementState(params[0])
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if errBlk := st.checkOpenLocked(); errBlk != nil {
		return errBlk
	}
	if st.closeOnCompletion {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func statementEnquoteLiteral(params []interface{}) interface{} {
	if _, errBlk := getStatementState(params[0]); errBlk != nil {
		return errBlk
	}
	sObj, ok := params[1].(*object.Object)
	if !ok || object.IsNull(sObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "val cannot be null")
	}
	s := object.GoStringFromStringObject(sObj)
	return object.StringObjectFromGoString("'" + strings.ReplaceAll(s, "'", "''") + "'")
}

func statementEnquoteNCharLiteral(params []interface{}) interface{} {
	if _, errBlk := getStatementState(params[0]); errBlk != nil {
		return errBlk
	}
	sObj, ok := params[1].(*object.Object)
	if !ok || object.IsNull(sObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "val cannot be null")
	}
	s := object.GoStringFromStringObject(sObj)
	return object.StringObjectFromGoString("N'" + strings.ReplaceAll(s, "'", "''") + "'")
}

func isSimpleSQLIdent(s string) bool {
	if len(s) == 0 || len(s) > 128 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		isAlpha := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
		isDigit := c >= '0' && c <= '9'
		if i == 0 && !isAlpha {
			return false
		}
		if !isAlpha && !isDigit && c != '_' {
			return false
		}
	}
	return true
}

func statementIsSimpleIdentifier(params []interface{}) interface{} {
	if _, errBlk := getStatementState(params[0]); errBlk != nil {
		return errBlk
	}
	sObj, ok := params[1].(*object.Object)
	if !ok || object.IsNull(sObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "identifier cannot be null")
	}
	if isSimpleSQLIdent(object.GoStringFromStringObject(sObj)) {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func statementEnquoteIdentifier(params []interface{}) interface{} {
	if _, errBlk := getStatementState(params[0]); errBlk != nil {
		return errBlk
	}
	sObj, ok := params[1].(*object.Object)
	if !ok || object.IsNull(sObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "identifier cannot be null")
	}
	alwaysQuoteVal, _ := ghelpers.GetInt64Val(params[2])
	alwaysQuote := alwaysQuoteVal != 0
	s := object.GoStringFromStringObject(sObj)
	if len(s) == 0 || len(s) > 128 || strings.ContainsRune(s, '\x00') {
		return ghelpers.GetGErrBlk(excNames.SQLException, "Invalid identifier")
	}
	if isSimpleSQLIdent(s) {
		if alwaysQuote {
			return object.StringObjectFromGoString(`"` + s + `"`)
		}
		return object.StringObjectFromGoString(s)
	}
	if strings.ContainsRune(s, '"') {
		return ghelpers.GetGErrBlk(excNames.SQLException, "Invalid identifier containing double quote")
	}
	return object.StringObjectFromGoString(`"` + s + `"`)
}

func statementToString(params []interface{}) interface{} {
	st, errBlk := getStatementState(params[0])
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	s := fmt.Sprintf("java.sql.Statement[closed=%v]", st.closed)
	st.mu.Unlock()
	return object.StringObjectFromGoString(s)
}
