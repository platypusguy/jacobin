/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaSql

import (
	"container/list"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/gfunction/javaLang"
	"jacobin/src/gfunction/javaUtil"
	"jacobin/src/object"
	"jacobin/src/types"
)

const (
	sqlExceptionClassName = "java/sql/SQLException"
	sqlStateFieldName     = "SQLState"
	vendorCodeFieldName   = "vendorCode"
	nextExcFieldName      = "next"
)

// Load_Sql_SQLException registers java.sql.SQLException constructors and methods.
func Load_Sql_SQLException() {
	ghelpers.MethodSignatures["java/sql/SQLException.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures["java/sql/SQLException.<init>()V"] =
		ghelpers.GMeth{
			ParamSlots:   0,
			GFunction:    sqlExceptionInitEmpty,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures["java/sql/SQLException.<init>(Ljava/lang/String;)V"] =
		ghelpers.GMeth{
			ParamSlots:   1,
			GFunction:    sqlExceptionInitReason,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures["java/sql/SQLException.<init>(Ljava/lang/String;Ljava/lang/String;)V"] =
		ghelpers.GMeth{
			ParamSlots:   2,
			GFunction:    sqlExceptionInitReasonState,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures["java/sql/SQLException.<init>(Ljava/lang/String;Ljava/lang/String;I)V"] =
		ghelpers.GMeth{
			ParamSlots:   3,
			GFunction:    sqlExceptionInitReasonStateCode,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures["java/sql/SQLException.<init>(Ljava/lang/Throwable;)V"] =
		ghelpers.GMeth{
			ParamSlots:   1,
			GFunction:    sqlExceptionInitCause,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures["java/sql/SQLException.<init>(Ljava/lang/String;Ljava/lang/Throwable;)V"] =
		ghelpers.GMeth{
			ParamSlots:   2,
			GFunction:    sqlExceptionInitReasonCause,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures["java/sql/SQLException.<init>(Ljava/lang/String;Ljava/lang/String;Ljava/lang/Throwable;)V"] =
		ghelpers.GMeth{
			ParamSlots:   3,
			GFunction:    sqlExceptionInitReasonStateCause,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures["java/sql/SQLException.<init>(Ljava/lang/String;Ljava/lang/String;ILjava/lang/Throwable;)V"] =
		ghelpers.GMeth{
			ParamSlots:   4,
			GFunction:    sqlExceptionInitFull,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures["java/sql/SQLException.getSQLState()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  sqlExceptionGetSQLState,
		}

	ghelpers.MethodSignatures["java/sql/SQLException.getErrorCode()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  sqlExceptionGetErrorCode,
		}

	ghelpers.MethodSignatures["java/sql/SQLException.getNextException()Ljava/sql/SQLException;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  sqlExceptionGetNextException,
		}

	ghelpers.MethodSignatures["java/sql/SQLException.setNextException(Ljava/sql/SQLException;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  sqlExceptionSetNextException,
		}

	ghelpers.MethodSignatures["java/sql/SQLException.iterator()Ljava/util/Iterator;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  sqlExceptionIterator,
		}

	ghelpers.MethodSignatures["java/sql/SQLException.getCause()Ljava/lang/Throwable;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  sqlExceptionGetCause,
		}
}

func unpackContextAndThis(params []interface{}, expectedArgs int) (*list.List, *object.Object, []interface{}, interface{}) {
	// With NeedsContext=true: [frameStack, this, args...]
	// Without context (unit tests): [this, args...]
	if len(params) == expectedArgs+2 {
		fs, _ := params[0].(*list.List)
		thisObj, ok := params[1].(*object.Object)
		if !ok || thisObj == nil {
			return nil, nil, nil, ghelpers.GetGErrBlk(excNames.NullPointerException, "SQLException: this is null")
		}
		return fs, thisObj, params[2:], nil
	}
	if len(params) == expectedArgs+1 {
		thisObj, ok := params[0].(*object.Object)
		if !ok || thisObj == nil {
			return nil, nil, nil, ghelpers.GetGErrBlk(excNames.NullPointerException, "SQLException: this is null")
		}
		return nil, thisObj, params[1:], nil
	}
	return nil, nil, nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "SQLException.<init>: invalid parameter count")
}

func initSQLExceptionFields(fs *list.List, thisObj *object.Object, reasonObj *object.Object, stateObj *object.Object, vendorCode int64, causeObj *object.Object) interface{} {
	if reasonObj == nil {
		reasonObj = object.Null
	}
	if stateObj == nil {
		stateObj = object.Null
	}
	if causeObj == nil {
		causeObj = object.Null
	}
	thisObj.ThMutex.Lock()
	thisObj.FieldTable["detailMessage"] = object.Field{Ftype: types.StringClassName, Fvalue: reasonObj}
	thisObj.FieldTable["cause"] = object.Field{Ftype: types.ClassNameThrowable, Fvalue: causeObj}
	thisObj.FieldTable[sqlStateFieldName] = object.Field{Ftype: types.StringClassName, Fvalue: stateObj}
	thisObj.FieldTable[vendorCodeFieldName] = object.Field{Ftype: types.Int, Fvalue: int64(int32(vendorCode))}
	thisObj.FieldTable[nextExcFieldName] = object.Field{Ftype: "Ljava/sql/SQLException;", Fvalue: object.Null}
	thisObj.ThMutex.Unlock()

	if fs != nil {
		_ = javaLang.FillInStackTrace([]interface{}{fs, thisObj})
	}
	return nil
}

func asObjOrNull(v interface{}) *object.Object {
	if v == nil {
		return object.Null
	}
	if o, ok := v.(*object.Object); ok && o != nil {
		return o
	}
	return object.Null
}

func sqlExceptionInitEmpty(params []interface{}) interface{} {
	fs, thisObj, _, errBlk := unpackContextAndThis(params, 0)
	if errBlk != nil {
		return errBlk
	}
	return initSQLExceptionFields(fs, thisObj, object.Null, object.Null, 0, object.Null)
}

func sqlExceptionInitReason(params []interface{}) interface{} {
	fs, thisObj, args, errBlk := unpackContextAndThis(params, 1)
	if errBlk != nil {
		return errBlk
	}
	return initSQLExceptionFields(fs, thisObj, asObjOrNull(args[0]), object.Null, 0, object.Null)
}

func sqlExceptionInitReasonState(params []interface{}) interface{} {
	fs, thisObj, args, errBlk := unpackContextAndThis(params, 2)
	if errBlk != nil {
		return errBlk
	}
	return initSQLExceptionFields(fs, thisObj, asObjOrNull(args[0]), asObjOrNull(args[1]), 0, object.Null)
}

func sqlExceptionInitReasonStateCode(params []interface{}) interface{} {
	fs, thisObj, args, errBlk := unpackContextAndThis(params, 3)
	if errBlk != nil {
		return errBlk
	}
	code, _ := ghelpers.GetInt64Val(args[2])
	return initSQLExceptionFields(fs, thisObj, asObjOrNull(args[0]), asObjOrNull(args[1]), code, object.Null)
}

func sqlExceptionInitCause(params []interface{}) interface{} {
	fs, thisObj, args, errBlk := unpackContextAndThis(params, 1)
	if errBlk != nil {
		return errBlk
	}
	causeObj := asObjOrNull(args[0])
	reasonObj := object.Null
	if !object.IsNull(causeObj) {
		causeObj.ThMutex.RLock()
		dm, ok := causeObj.FieldTable["detailMessage"]
		causeObj.ThMutex.RUnlock()
		if ok {
			if sObj, ok := dm.Fvalue.(*object.Object); ok && !object.IsNull(sObj) {
				reasonObj = sObj
			}
		}
	}
	return initSQLExceptionFields(fs, thisObj, reasonObj, object.Null, 0, causeObj)
}

func sqlExceptionInitReasonCause(params []interface{}) interface{} {
	fs, thisObj, args, errBlk := unpackContextAndThis(params, 2)
	if errBlk != nil {
		return errBlk
	}
	return initSQLExceptionFields(fs, thisObj, asObjOrNull(args[0]), object.Null, 0, asObjOrNull(args[1]))
}

func sqlExceptionInitReasonStateCause(params []interface{}) interface{} {
	fs, thisObj, args, errBlk := unpackContextAndThis(params, 3)
	if errBlk != nil {
		return errBlk
	}
	return initSQLExceptionFields(fs, thisObj, asObjOrNull(args[0]), asObjOrNull(args[1]), 0, asObjOrNull(args[2]))
}

func sqlExceptionInitFull(params []interface{}) interface{} {
	fs, thisObj, args, errBlk := unpackContextAndThis(params, 4)
	if errBlk != nil {
		return errBlk
	}
	code, _ := ghelpers.GetInt64Val(args[2])
	return initSQLExceptionFields(fs, thisObj, asObjOrNull(args[0]), asObjOrNull(args[1]), code, asObjOrNull(args[3]))
}

func sqlExceptionGetSQLState(params []interface{}) interface{} {
	thisObj, ok := params[0].(*object.Object)
	if !ok || object.IsNull(thisObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SQLException.getSQLState: this is null")
	}
	thisObj.ThMutex.RLock()
	fld, exists := thisObj.FieldTable[sqlStateFieldName]
	thisObj.ThMutex.RUnlock()
	if !exists {
		return object.Null
	}
	return asObjOrNull(fld.Fvalue)
}

func sqlExceptionGetErrorCode(params []interface{}) interface{} {
	thisObj, ok := params[0].(*object.Object)
	if !ok || object.IsNull(thisObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SQLException.getErrorCode: this is null")
	}
	thisObj.ThMutex.RLock()
	fld, exists := thisObj.FieldTable[vendorCodeFieldName]
	thisObj.ThMutex.RUnlock()
	if !exists {
		return int64(0)
	}
	if v, ok := fld.Fvalue.(int64); ok {
		return int64(int32(v))
	}
	return int64(0)
}

func sqlExceptionGetNextException(params []interface{}) interface{} {
	thisObj, ok := params[0].(*object.Object)
	if !ok || object.IsNull(thisObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SQLException.getNextException: this is null")
	}
	thisObj.ThMutex.RLock()
	fld, exists := thisObj.FieldTable[nextExcFieldName]
	thisObj.ThMutex.RUnlock()
	if !exists {
		return object.Null
	}
	return asObjOrNull(fld.Fvalue)
}

func sqlExceptionSetNextException(params []interface{}) interface{} {
	thisObj, ok := params[0].(*object.Object)
	if !ok || object.IsNull(thisObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SQLException.setNextException: this is null")
	}
	nextEx := asObjOrNull(params[1])
	curr := thisObj
	for {
		curr.ThMutex.Lock()
		fld, exists := curr.FieldTable[nextExcFieldName]
		var nextObj *object.Object
		if exists {
			nextObj = asObjOrNull(fld.Fvalue)
		} else {
			nextObj = object.Null
		}
		if object.IsNull(nextObj) {
			curr.FieldTable[nextExcFieldName] = object.Field{Ftype: "Ljava/sql/SQLException;", Fvalue: nextEx}
			curr.ThMutex.Unlock()
			return nil
		}
		curr.ThMutex.Unlock()
		if nextObj == curr {
			return nil
		}
		curr = nextObj
	}
}

func sqlExceptionGetCause(params []interface{}) interface{} {
	thisObj, ok := params[0].(*object.Object)
	if !ok || object.IsNull(thisObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SQLException.getCause: this is null")
	}
	thisObj.ThMutex.RLock()
	fld, exists := thisObj.FieldTable["cause"]
	thisObj.ThMutex.RUnlock()
	if !exists {
		return object.Null
	}
	return asObjOrNull(fld.Fvalue)
}

func sqlExceptionIterator(params []interface{}) interface{} {
	thisObj, ok := params[0].(*object.Object)
	if !ok || object.IsNull(thisObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SQLException.iterator: this is null")
	}
	var elems []interface{}
	visited := make(map[*object.Object]bool)
	curr := thisObj
	for curr != nil && !object.IsNull(curr) && !visited[curr] {
		visited[curr] = true
		elems = append(elems, curr)
		// Include cause chain
		curr.ThMutex.RLock()
		causeFld, hasCause := curr.FieldTable["cause"]
		nextFld, hasNext := curr.FieldTable[nextExcFieldName]
		curr.ThMutex.RUnlock()
		if hasCause {
			causeObj := asObjOrNull(causeFld.Fvalue)
			for causeObj != nil && !object.IsNull(causeObj) && !visited[causeObj] {
				visited[causeObj] = true
				elems = append(elems, causeObj)
				causeObj.ThMutex.RLock()
				cf, ok := causeObj.FieldTable["cause"]
				causeObj.ThMutex.RUnlock()
				if !ok {
					break
				}
				causeObj = asObjOrNull(cf.Fvalue)
			}
		}
		if hasNext {
			curr = asObjOrNull(nextFld.Fvalue)
		} else {
			curr = nil
		}
	}

	alClassName := "java/util/ArrayList"
	listObj := object.MakeEmptyObjectWithClassName(&alClassName)
	listObj.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: elems}
	return javaUtil.NewIterator(listObj)
}
