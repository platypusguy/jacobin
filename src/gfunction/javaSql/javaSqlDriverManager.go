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
	"jacobin/src/types"
	"os"
	"sync"
)

type registeredDriverEntry struct {
	driver *object.Object
	action *object.Object
}

var (
	dmMu            sync.RWMutex
	dmLoginTimeout  int32
	dmLogWriter     *object.Object = object.Null
	dmLogStream     *object.Object = object.Null
	dmDrivers       []registeredDriverEntry
)

func resetDriverManagerState() {
	dmMu.Lock()
	defer dmMu.Unlock()
	dmLoginTimeout = 0
	dmLogWriter = object.Null
	dmLogStream = object.Null
	dmDrivers = nil
}

// Load_Sql_DriverManager registers java.sql.DriverManager methods.
func Load_Sql_DriverManager() {
	ghelpers.MethodSignatures["java/sql/DriverManager.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures["java/sql/DriverManager.getConnection(Ljava/lang/String;)Ljava/sql/Connection;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  driverManagerGetConnection1,
		}

	ghelpers.MethodSignatures["java/sql/DriverManager.getConnection(Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;)Ljava/sql/Connection;"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  driverManagerGetConnection3,
		}

	ghelpers.MethodSignatures["java/sql/DriverManager.getConnection(Ljava/lang/String;Ljava/util/Properties;)Ljava/sql/Connection;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  driverManagerGetConnectionProps,
		}

	ghelpers.MethodSignatures["java/sql/DriverManager.getLoginTimeout()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  driverManagerGetLoginTimeout,
		}

	ghelpers.MethodSignatures["java/sql/DriverManager.setLoginTimeout(I)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  driverManagerSetLoginTimeout,
		}

	ghelpers.MethodSignatures["java/sql/DriverManager.getLogWriter()Ljava/io/PrintWriter;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  driverManagerGetLogWriter,
		}

	ghelpers.MethodSignatures["java/sql/DriverManager.setLogWriter(Ljava/io/PrintWriter;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  driverManagerSetLogWriter,
		}

	ghelpers.MethodSignatures["java/sql/DriverManager.getLogStream()Ljava/io/PrintStream;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  driverManagerGetLogStream,
		}

	ghelpers.MethodSignatures["java/sql/DriverManager.setLogStream(Ljava/io/PrintStream;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  driverManagerSetLogStream,
		}

	ghelpers.MethodSignatures["java/sql/DriverManager.println(Ljava/lang/String;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  driverManagerPrintln,
		}

	ghelpers.MethodSignatures["java/sql/DriverManager.registerDriver(Ljava/sql/Driver;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  driverManagerRegisterDriver1,
		}

	ghelpers.MethodSignatures["java/sql/DriverManager.registerDriver(Ljava/sql/Driver;Ljava/sql/DriverAction;)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  driverManagerRegisterDriver2,
		}

	ghelpers.MethodSignatures["java/sql/DriverManager.deregisterDriver(Ljava/sql/Driver;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  driverManagerDeregisterDriver,
		}

	ghelpers.MethodSignatures["java/sql/DriverManager.getDriver(Ljava/lang/String;)Ljava/sql/Driver;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  driverManagerGetDriver,
		}

	ghelpers.MethodSignatures["java/sql/DriverManager.getDrivers()Ljava/util/Enumeration;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/sql/DriverManager.drivers()Ljava/util/stream/Stream;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.TrapFunction,
		}
}

func driverManagerOpenConnection(urlObj *object.Object, user, password string, props map[string]string) interface{} {
	if urlObj == nil || object.IsNull(urlObj) {
		return ghelpers.GetGErrBlk(excNames.SQLException, "The url cannot be null")
	}
	rawURL := object.GoStringFromStringObject(urlObj)
	tx, err := openSQLTxContext(rawURL)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.SQLException, err.Error())
	}
	return newConnectionObject(rawURL, tx, user, password, props)
}

func driverManagerGetConnection1(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.SQLException, "DriverManager.getConnection: missing url")
	}
	urlObj, _ := params[0].(*object.Object)
	return driverManagerOpenConnection(urlObj, "", "", nil)
}

func driverManagerGetConnection3(params []interface{}) interface{} {
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.SQLException, "DriverManager.getConnection: missing arguments")
	}
	urlObj, _ := params[0].(*object.Object)
	user := ""
	if uObj, ok := params[1].(*object.Object); ok && !object.IsNull(uObj) {
		user = object.GoStringFromStringObject(uObj)
	}
	password := ""
	if pObj, ok := params[2].(*object.Object); ok && !object.IsNull(pObj) {
		password = object.GoStringFromStringObject(pObj)
	}
	return driverManagerOpenConnection(urlObj, user, password, nil)
}

func driverManagerGetConnectionProps(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.SQLException, "DriverManager.getConnection: missing arguments")
	}
	urlObj, _ := params[0].(*object.Object)
	props := make(map[string]string)
	user := ""
	password := ""
	if pObj, ok := params[1].(*object.Object); ok && !object.IsNull(pObj) {
		pObj.ThMutex.RLock()
		fld, exists := pObj.FieldTable[types.FieldNameProperties]
		pObj.ThMutex.RUnlock()
		if exists {
			if m, ok := fld.Fvalue.(types.DefProperties); ok {
				for k, v := range m {
					props[k] = v
				}
				user = m["user"]
				password = m["password"]
			}
		}
	}
	return driverManagerOpenConnection(urlObj, user, password, props)
}

func driverManagerGetLoginTimeout([]interface{}) interface{} {
	dmMu.RLock()
	v := dmLoginTimeout
	dmMu.RUnlock()
	return int64(v)
}

func driverManagerSetLoginTimeout(params []interface{}) interface{} {
	if len(params) < 1 {
		return nil
	}
	v, _ := ghelpers.GetInt64Val(params[0])
	dmMu.Lock()
	dmLoginTimeout = int32(v)
	dmMu.Unlock()
	return nil
}

func driverManagerGetLogWriter([]interface{}) interface{} {
	dmMu.RLock()
	w := dmLogWriter
	dmMu.RUnlock()
	if w == nil {
		return object.Null
	}
	return w
}

func driverManagerSetLogWriter(params []interface{}) interface{} {
	dmMu.Lock()
	if len(params) >= 1 {
		dmLogWriter = asObjOrNull(params[0])
	} else {
		dmLogWriter = object.Null
	}
	dmMu.Unlock()
	return nil
}

func driverManagerGetLogStream([]interface{}) interface{} {
	dmMu.RLock()
	s := dmLogStream
	dmMu.RUnlock()
	if s == nil {
		return object.Null
	}
	return s
}

func driverManagerSetLogStream(params []interface{}) interface{} {
	dmMu.Lock()
	if len(params) >= 1 {
		dmLogStream = asObjOrNull(params[0])
	} else {
		dmLogStream = object.Null
	}
	dmMu.Unlock()
	return nil
}

func driverManagerPrintln(params []interface{}) interface{} {
	if len(params) < 1 {
		return nil
	}
	dmMu.RLock()
	hasWriter := dmLogWriter != nil && !object.IsNull(dmLogWriter)
	hasStream := dmLogStream != nil && !object.IsNull(dmLogStream)
	dmMu.RUnlock()
	if !hasWriter && !hasStream {
		return nil
	}
	msg := ""
	if sObj, ok := params[0].(*object.Object); ok && !object.IsNull(sObj) {
		msg = object.GoStringFromStringObject(sObj)
	}
	if hasStream {
		if f, ok := dmLogStream.FieldTable[ghelpers.FileHandle].Fvalue.(*os.File); ok && f != nil {
			_, _ = fmt.Fprintln(f, msg)
		}
	}
	return nil
}

func driverManagerRegisterDriver1(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DriverManager.registerDriver: driver is null")
	}
	drv := asObjOrNull(params[0])
	if object.IsNull(drv) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DriverManager.registerDriver: driver is null")
	}
	dmMu.Lock()
	defer dmMu.Unlock()
	for _, e := range dmDrivers {
		if e.driver == drv {
			return nil
		}
	}
	dmDrivers = append(dmDrivers, registeredDriverEntry{driver: drv, action: object.Null})
	return nil
}

func driverManagerRegisterDriver2(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DriverManager.registerDriver: missing arguments")
	}
	drv := asObjOrNull(params[0])
	if object.IsNull(drv) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DriverManager.registerDriver: driver is null")
	}
	act := asObjOrNull(params[1])
	dmMu.Lock()
	defer dmMu.Unlock()
	for _, e := range dmDrivers {
		if e.driver == drv {
			return nil
		}
	}
	dmDrivers = append(dmDrivers, registeredDriverEntry{driver: drv, action: act})
	return nil
}

func driverManagerDeregisterDriver(params []interface{}) interface{} {
	if len(params) < 1 {
		return nil
	}
	drv := asObjOrNull(params[0])
	if object.IsNull(drv) {
		return nil
	}
	dmMu.Lock()
	defer dmMu.Unlock()
	for i, e := range dmDrivers {
		if e.driver == drv {
			dmDrivers = append(dmDrivers[:i], dmDrivers[i+1:]...)
			break
		}
	}
	return nil
}

func driverManagerGetDriver(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.SQLException, "No suitable driver")
	}
	urlObj, ok := params[0].(*object.Object)
	if !ok || object.IsNull(urlObj) {
		return ghelpers.GetGErrBlk(excNames.SQLException, "No suitable driver")
	}
	rawURL := object.GoStringFromStringObject(urlObj)
	if _, _, err := parseJDBCURLToDSN(rawURL); err != nil {
		return ghelpers.GetGErrBlk(excNames.SQLException, err.Error())
	}
	dmMu.RLock()
	defer dmMu.RUnlock()
	if len(dmDrivers) > 0 {
		return dmDrivers[0].driver
	}
	drvClass := "java/sql/Driver"
	return object.MakeEmptyObjectWithClassName(&drvClass)
}
