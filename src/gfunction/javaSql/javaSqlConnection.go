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
	"sync"
)

var connectionClassName = "java/sql/Connection"

const (
	connTransactionNone            int64 = 0
	connTransactionReadUncommitted int64 = 1
	connTransactionReadCommitted   int64 = 2
	connTransactionRepeatableRead  int64 = 4
	connTransactionSerializable    int64 = 8
)

const connStateField = "sqlConnState"

type sqlConnectionState struct {
	mu             sync.Mutex
	url            string
	user           string
	password       string
	tx             *sqlTxContext
	closed         bool
	isolationLevel int64
	catalog        string
	schema         string
	holdability    int64
	networkTimeout int64
	clientInfo     map[string]string
	statements     []*sqlStatementState
}

func newConnectionObject(rawURL string, tx *sqlTxContext, user, password string, props map[string]string) *object.Object {
	ci := make(map[string]string)
	for k, v := range props {
		ci[k] = v
	}
	st := &sqlConnectionState{
		url:            rawURL,
		user:           user,
		password:       password,
		tx:             tx,
		closed:         false,
		isolationLevel: connTransactionSerializable,
		catalog:        "",
		schema:         "main",
		holdability:    rsHoldCursorsOverCommit,
		networkTimeout: 0,
		clientInfo:     ci,
	}
	obj := object.MakeEmptyObjectWithClassName(&connectionClassName)
	obj.FieldTable[connStateField] = object.Field{Ftype: types.Ref, Fvalue: st}
	return obj
}

func getConnectionState(param interface{}) (*sqlConnectionState, interface{}) {
	obj, ok := param.(*object.Object)
	if !ok || object.IsNull(obj) {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, "Connection: object is null")
	}
	obj.ThMutex.RLock()
	fld, exists := obj.FieldTable[connStateField]
	obj.ThMutex.RUnlock()
	if !exists {
		return nil, ghelpers.GetGErrBlk(excNames.SQLException, "Connection: invalid connection state")
	}
	st, ok := fld.Fvalue.(*sqlConnectionState)
	if !ok || st == nil {
		return nil, ghelpers.GetGErrBlk(excNames.SQLException, "Connection: invalid connection state")
	}
	return st, nil
}

func connectionClinit([]interface{}) interface{} {
	_ = statics.AddStatic("java/sql/Connection.TRANSACTION_NONE", statics.Static{Type: types.Int, Value: connTransactionNone})
	_ = statics.AddStatic("java/sql/Connection.TRANSACTION_READ_UNCOMMITTED", statics.Static{Type: types.Int, Value: connTransactionReadUncommitted})
	_ = statics.AddStatic("java/sql/Connection.TRANSACTION_READ_COMMITTED", statics.Static{Type: types.Int, Value: connTransactionReadCommitted})
	_ = statics.AddStatic("java/sql/Connection.TRANSACTION_REPEATABLE_READ", statics.Static{Type: types.Int, Value: connTransactionRepeatableRead})
	_ = statics.AddStatic("java/sql/Connection.TRANSACTION_SERIALIZABLE", statics.Static{Type: types.Int, Value: connTransactionSerializable})
	return nil
}

// Load_Sql_Connection registers java.sql.Connection methods.
func Load_Sql_Connection() {
	ghelpers.MethodSignatures["java/sql/Connection.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: connectionClinit}

	ghelpers.MethodSignatures["java/sql/Connection.createStatement()Ljava/sql/Statement;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: connectionCreateStatement0}

	ghelpers.MethodSignatures["java/sql/Connection.createStatement(II)Ljava/sql/Statement;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: connectionCreateStatement2}

	ghelpers.MethodSignatures["java/sql/Connection.createStatement(III)Ljava/sql/Statement;"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: connectionCreateStatement3}

	ghelpers.MethodSignatures["java/sql/Connection.close()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: connectionClose}

	ghelpers.MethodSignatures["java/sql/Connection.isClosed()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: connectionIsClosed}

	ghelpers.MethodSignatures["java/sql/Connection.getAutoCommit()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: connectionGetAutoCommit}

	ghelpers.MethodSignatures["java/sql/Connection.setAutoCommit(Z)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: connectionSetAutoCommit}

	ghelpers.MethodSignatures["java/sql/Connection.commit()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: connectionCommit}

	ghelpers.MethodSignatures["java/sql/Connection.rollback()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: connectionRollback}

	ghelpers.MethodSignatures["java/sql/Connection.isReadOnly()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: connectionIsReadOnly}

	ghelpers.MethodSignatures["java/sql/Connection.setReadOnly(Z)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: connectionSetReadOnly}

	ghelpers.MethodSignatures["java/sql/Connection.getTransactionIsolation()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: connectionGetTransactionIsolation}

	ghelpers.MethodSignatures["java/sql/Connection.setTransactionIsolation(I)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: connectionSetTransactionIsolation}

	ghelpers.MethodSignatures["java/sql/Connection.getCatalog()Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: connectionGetCatalog}

	ghelpers.MethodSignatures["java/sql/Connection.setCatalog(Ljava/lang/String;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: connectionSetCatalog}

	ghelpers.MethodSignatures["java/sql/Connection.getSchema()Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: connectionGetSchema}

	ghelpers.MethodSignatures["java/sql/Connection.setSchema(Ljava/lang/String;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: connectionSetSchema}

	ghelpers.MethodSignatures["java/sql/Connection.getHoldability()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: connectionGetHoldability}

	ghelpers.MethodSignatures["java/sql/Connection.setHoldability(I)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: connectionSetHoldability}

	ghelpers.MethodSignatures["java/sql/Connection.nativeSQL(Ljava/lang/String;)Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: connectionNativeSQL}

	ghelpers.MethodSignatures["java/sql/Connection.isValid(I)Z"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: connectionIsValid}

	ghelpers.MethodSignatures["java/sql/Connection.getWarnings()Ljava/sql/SQLWarning;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: connectionGetWarnings}

	ghelpers.MethodSignatures["java/sql/Connection.clearWarnings()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: connectionClearWarnings}

	ghelpers.MethodSignatures["java/sql/Connection.getNetworkTimeout()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: connectionGetNetworkTimeout}

	ghelpers.MethodSignatures["java/sql/Connection.setNetworkTimeout(Ljava/util/concurrent/Executor;I)V"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: connectionSetNetworkTimeout}

	ghelpers.MethodSignatures["java/sql/Connection.getClientInfo(Ljava/lang/String;)Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: connectionGetClientInfoKey}

	ghelpers.MethodSignatures["java/sql/Connection.setClientInfo(Ljava/lang/String;Ljava/lang/String;)V"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: connectionSetClientInfoKey}

	ghelpers.MethodSignatures["java/sql/Connection.beginRequest()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.JustReturn}

	ghelpers.MethodSignatures["java/sql/Connection.endRequest()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.JustReturn}

	ghelpers.MethodSignatures["java/sql/Connection.isWrapperFor(Ljava/lang/Class;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: sqlIsWrapperFor}

	ghelpers.MethodSignatures["java/sql/Connection.unwrap(Ljava/lang/Class;)Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: sqlUnwrap}

	ghelpers.MethodSignatures["java/sql/Connection.toString()Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: connectionToString}

	// Trapped methods not yet implemented
	ghelpers.MethodSignatures["java/sql/Connection.prepareStatement(Ljava/lang/String;)Ljava/sql/PreparedStatement;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: ghelpers.TrapFunction}
	ghelpers.MethodSignatures["java/sql/Connection.prepareStatement(Ljava/lang/String;II)Ljava/sql/PreparedStatement;"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: ghelpers.TrapFunction}
	ghelpers.MethodSignatures["java/sql/Connection.prepareStatement(Ljava/lang/String;III)Ljava/sql/PreparedStatement;"] =
		ghelpers.GMeth{ParamSlots: 4, GFunction: ghelpers.TrapFunction}
	ghelpers.MethodSignatures["java/sql/Connection.prepareStatement(Ljava/lang/String;I)Ljava/sql/PreparedStatement;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: ghelpers.TrapFunction}
	ghelpers.MethodSignatures["java/sql/Connection.prepareStatement(Ljava/lang/String;[I)Ljava/sql/PreparedStatement;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: ghelpers.TrapFunction}
	ghelpers.MethodSignatures["java/sql/Connection.prepareStatement(Ljava/lang/String;[Ljava/lang/String;)Ljava/sql/PreparedStatement;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: ghelpers.TrapFunction}
	ghelpers.MethodSignatures["java/sql/Connection.prepareCall(Ljava/lang/String;)Ljava/sql/CallableStatement;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: ghelpers.TrapFunction}
	ghelpers.MethodSignatures["java/sql/Connection.getMetaData()Ljava/sql/DatabaseMetaData;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.TrapFunction}
	ghelpers.MethodSignatures["java/sql/Connection.setSavepoint()Ljava/sql/Savepoint;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.TrapFunction}
	ghelpers.MethodSignatures["java/sql/Connection.setSavepoint(Ljava/lang/String;)Ljava/sql/Savepoint;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: ghelpers.TrapFunction}
	ghelpers.MethodSignatures["java/sql/Connection.rollback(Ljava/sql/Savepoint;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: ghelpers.TrapFunction}
	ghelpers.MethodSignatures["java/sql/Connection.releaseSavepoint(Ljava/sql/Savepoint;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: ghelpers.TrapFunction}
}

func connectionCreateStatement0(params []interface{}) interface{} {
	st, errBlk := getConnectionState(params[0])
	if errBlk != nil {
		return errBlk
	}
	connObj := params[0].(*object.Object)
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "Connection is closed")
	}
	stmtObj, stmtState := newStatementObject(connObj, st, rsTypeForwardOnly, rsConcurReadOnly, st.holdability)
	st.statements = append(st.statements, stmtState)
	return stmtObj
}

func connectionCreateStatement2(params []interface{}) interface{} {
	st, errBlk := getConnectionState(params[0])
	if errBlk != nil {
		return errBlk
	}
	rsType, _ := ghelpers.GetInt64Val(params[1])
	rsConcur, _ := ghelpers.GetInt64Val(params[2])
	connObj := params[0].(*object.Object)
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "Connection is closed")
	}
	stmtObj, stmtState := newStatementObject(connObj, st, rsType, rsConcur, st.holdability)
	st.statements = append(st.statements, stmtState)
	return stmtObj
}

func connectionCreateStatement3(params []interface{}) interface{} {
	st, errBlk := getConnectionState(params[0])
	if errBlk != nil {
		return errBlk
	}
	rsType, _ := ghelpers.GetInt64Val(params[1])
	rsConcur, _ := ghelpers.GetInt64Val(params[2])
	rsHold, _ := ghelpers.GetInt64Val(params[3])
	connObj := params[0].(*object.Object)
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "Connection is closed")
	}
	stmtObj, stmtState := newStatementObject(connObj, st, rsType, rsConcur, rsHold)
	st.statements = append(st.statements, stmtState)
	return stmtObj
}

func connectionClose(params []interface{}) interface{} {
	st, errBlk := getConnectionState(params[0])
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return nil
	}
	for _, stmt := range st.statements {
		stmt.closeInternal()
	}
	st.statements = nil
	st.tx.close()
	st.closed = true
	return nil
}

func connectionIsClosed(params []interface{}) interface{} {
	st, errBlk := getConnectionState(params[0])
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

func connectionGetAutoCommit(params []interface{}) interface{} {
	st, errBlk := getConnectionState(params[0])
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "Connection is closed")
	}
	if st.tx.autoCommit {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func connectionSetAutoCommit(params []interface{}) interface{} {
	st, errBlk := getConnectionState(params[0])
	if errBlk != nil {
		return errBlk
	}
	v, _ := ghelpers.GetInt64Val(params[1])
	newAuto := v != 0
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "Connection is closed")
	}
	if err := st.tx.setAutoCommit(newAuto); err != nil {
		return ghelpers.GetGErrBlk(excNames.SQLException, err.Error())
	}
	return nil
}

func connectionCommit(params []interface{}) interface{} {
	st, errBlk := getConnectionState(params[0])
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "Connection is closed")
	}
	if st.tx.autoCommit {
		return ghelpers.GetGErrBlk(excNames.SQLException, "Cannot commit when autoCommit is enabled")
	}
	if err := st.tx.commit(); err != nil {
		return ghelpers.GetGErrBlk(excNames.SQLException, err.Error())
	}
	return nil
}

func connectionRollback(params []interface{}) interface{} {
	st, errBlk := getConnectionState(params[0])
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "Connection is closed")
	}
	if st.tx.autoCommit {
		return ghelpers.GetGErrBlk(excNames.SQLException, "Cannot rollback when autoCommit is enabled")
	}
	if err := st.tx.rollback(); err != nil {
		return ghelpers.GetGErrBlk(excNames.SQLException, err.Error())
	}
	return nil
}

func connectionIsReadOnly(params []interface{}) interface{} {
	st, errBlk := getConnectionState(params[0])
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "Connection is closed")
	}
	if st.tx.readOnly {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func connectionSetReadOnly(params []interface{}) interface{} {
	st, errBlk := getConnectionState(params[0])
	if errBlk != nil {
		return errBlk
	}
	v, _ := ghelpers.GetInt64Val(params[1])
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "Connection is closed")
	}
	st.tx.mu.Lock()
	st.tx.readOnly = v != 0
	st.tx.mu.Unlock()
	return nil
}

func connectionGetTransactionIsolation(params []interface{}) interface{} {
	st, errBlk := getConnectionState(params[0])
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "Connection is closed")
	}
	return st.isolationLevel
}

func connectionSetTransactionIsolation(params []interface{}) interface{} {
	st, errBlk := getConnectionState(params[0])
	if errBlk != nil {
		return errBlk
	}
	level, _ := ghelpers.GetInt64Val(params[1])
	switch level {
	case connTransactionNone, connTransactionReadUncommitted, connTransactionReadCommitted, connTransactionRepeatableRead, connTransactionSerializable:
	default:
		return ghelpers.GetGErrBlk(excNames.SQLException, fmt.Sprintf("Invalid transaction isolation level: %d", level))
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "Connection is closed")
	}
	st.isolationLevel = level
	return nil
}

func connectionGetCatalog(params []interface{}) interface{} {
	st, errBlk := getConnectionState(params[0])
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "Connection is closed")
	}
	if st.catalog == "" {
		return object.Null
	}
	return object.StringObjectFromGoString(st.catalog)
}

func connectionSetCatalog(params []interface{}) interface{} {
	st, errBlk := getConnectionState(params[0])
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "Connection is closed")
	}
	if sObj, ok := params[1].(*object.Object); ok && !object.IsNull(sObj) {
		st.catalog = object.GoStringFromStringObject(sObj)
	} else {
		st.catalog = ""
	}
	return nil
}

func connectionGetSchema(params []interface{}) interface{} {
	st, errBlk := getConnectionState(params[0])
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "Connection is closed")
	}
	if st.schema == "" {
		return object.Null
	}
	return object.StringObjectFromGoString(st.schema)
}

func connectionSetSchema(params []interface{}) interface{} {
	st, errBlk := getConnectionState(params[0])
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "Connection is closed")
	}
	if sObj, ok := params[1].(*object.Object); ok && !object.IsNull(sObj) {
		st.schema = object.GoStringFromStringObject(sObj)
	} else {
		st.schema = ""
	}
	return nil
}

func connectionGetHoldability(params []interface{}) interface{} {
	st, errBlk := getConnectionState(params[0])
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "Connection is closed")
	}
	return st.holdability
}

func connectionSetHoldability(params []interface{}) interface{} {
	st, errBlk := getConnectionState(params[0])
	if errBlk != nil {
		return errBlk
	}
	h, _ := ghelpers.GetInt64Val(params[1])
	if h != rsHoldCursorsOverCommit && h != rsCloseCursorsAtCommit {
		return ghelpers.GetGErrBlk(excNames.SQLException, fmt.Sprintf("Invalid holdability: %d", h))
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "Connection is closed")
	}
	st.holdability = h
	return nil
}

func connectionNativeSQL(params []interface{}) interface{} {
	st, errBlk := getConnectionState(params[0])
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	closed := st.closed
	st.mu.Unlock()
	if closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "Connection is closed")
	}
	return asObjOrNull(params[1])
}

func connectionIsValid(params []interface{}) interface{} {
	st, errBlk := getConnectionState(params[0])
	if errBlk != nil {
		return errBlk
	}
	timeout, _ := ghelpers.GetInt64Val(params[1])
	if int32(timeout) < 0 {
		return ghelpers.GetGErrBlk(excNames.SQLException, "timeout must be >= 0")
	}
	st.mu.Lock()
	closed := st.closed
	st.mu.Unlock()
	if closed {
		return types.JavaBoolFalse
	}
	return types.JavaBoolTrue
}

func connectionGetWarnings(params []interface{}) interface{} {
	st, errBlk := getConnectionState(params[0])
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	closed := st.closed
	st.mu.Unlock()
	if closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "Connection is closed")
	}
	return object.Null
}

func connectionClearWarnings(params []interface{}) interface{} {
	st, errBlk := getConnectionState(params[0])
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	closed := st.closed
	st.mu.Unlock()
	if closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "Connection is closed")
	}
	return nil
}

func connectionGetNetworkTimeout(params []interface{}) interface{} {
	st, errBlk := getConnectionState(params[0])
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "Connection is closed")
	}
	return st.networkTimeout
}

func connectionSetNetworkTimeout(params []interface{}) interface{} {
	st, errBlk := getConnectionState(params[0])
	if errBlk != nil {
		return errBlk
	}
	ms, _ := ghelpers.GetInt64Val(params[2])
	if int32(ms) < 0 {
		return ghelpers.GetGErrBlk(excNames.SQLException, "networkTimeout must be >= 0")
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "Connection is closed")
	}
	st.networkTimeout = int64(int32(ms))
	return nil
}

func connectionGetClientInfoKey(params []interface{}) interface{} {
	st, errBlk := getConnectionState(params[0])
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "Connection is closed")
	}
	kObj, ok := params[1].(*object.Object)
	if !ok || object.IsNull(kObj) {
		return object.Null
	}
	key := object.GoStringFromStringObject(kObj)
	if val, exists := st.clientInfo[key]; exists {
		return object.StringObjectFromGoString(val)
	}
	return object.Null
}

func connectionSetClientInfoKey(params []interface{}) interface{} {
	st, errBlk := getConnectionState(params[0])
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SQLException, "Connection is closed")
	}
	kObj, ok := params[1].(*object.Object)
	if !ok || object.IsNull(kObj) {
		return nil
	}
	key := object.GoStringFromStringObject(kObj)
	if vObj, ok := params[2].(*object.Object); ok && !object.IsNull(vObj) {
		st.clientInfo[key] = object.GoStringFromStringObject(vObj)
	} else {
		delete(st.clientInfo, key)
	}
	return nil
}

func connectionToString(params []interface{}) interface{} {
	st, errBlk := getConnectionState(params[0])
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	s := fmt.Sprintf("java.sql.Connection[url=%s, closed=%v]", st.url, st.closed)
	st.mu.Unlock()
	return object.StringObjectFromGoString(s)
}

// Shared Wrapper helpers for Connection, Statement, and ResultSet.
func sqlIsWrapperFor(params []interface{}) interface{} {
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return types.JavaBoolFalse
	}
	ifaceObj, ok := params[1].(*object.Object)
	if !ok || object.IsNull(ifaceObj) {
		return types.JavaBoolFalse
	}
	selfClass := object.GoStringFromStringPoolIndex(self.KlassName)
	targetClass := ""
	if nameFld, exists := ifaceObj.FieldTable["name"]; exists {
		if sObj, ok := nameFld.Fvalue.(*object.Object); ok && !object.IsNull(sObj) {
			targetClass = object.GoStringFromStringObject(sObj)
		}
	}
	if targetClass == "" {
		return types.JavaBoolFalse
	}
	// Compare normalized names (dots vs slashes)
	dotSelf := replaceSlashWithDot(selfClass)
	if targetClass == dotSelf || targetClass == selfClass || targetClass == "java.sql.Wrapper" || targetClass == "java.lang.AutoCloseable" || targetClass == "java.lang.Object" {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func sqlUnwrap(params []interface{}) interface{} {
	if sqlIsWrapperFor(params) == types.JavaBoolTrue {
		return params[0]
	}
	return ghelpers.GetGErrBlk(excNames.SQLException, "Object is not a wrapper for the requested interface")
}

func replaceSlashWithDot(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c == '/' {
			b[i] = '.'
		}
	}
	return string(b)
}
