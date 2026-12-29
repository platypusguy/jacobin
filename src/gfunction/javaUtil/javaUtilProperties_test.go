package javaUtil

import (
	"bytes"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"
	"reflect"
	"strings"
	"testing"
)

// Helpers
func newPropertiesObj() *object.Object {
	return object.MakeEmptyObjectWithClassName(&types.ClassNameProperties)
}

func propInit(t *testing.T, p *object.Object) {
	t.Helper()
	if ret := PropertiesInit([]interface{}{p}); ret != nil {
		t.Fatalf("PropertiesInit returned error: %v", ret)
	}
}

func s(str string) *object.Object { return object.StringObjectFromGoString(str) }

func expectErrType(t *testing.T, got interface{}, expected int) {
	t.Helper()
	geb, ok := got.(*ghelpers.GErrBlk)
	if !ok {
		t.Fatalf("expected error block, got %T", got)
	}
	if geb.ExceptionType != expected {
		t.Fatalf("expected exception type %d, got %d", expected, geb.ExceptionType)
	}
}

func TestProperties_Set_Get_Size_Remove_ToString(t *testing.T) {
	globals.InitStringPool()

	p := newPropertiesObj()
	propInit(t, p)

	// Initially empty size
	if sz := propertiesSize([]interface{}{p}).(int64); sz != 0 {
		t.Fatalf("expected initial size 0, got %d", sz)
	}

	// getProperty missing -> null
	if v := propertiesGetProperty([]interface{}{p, s("missing")}); v != object.Null {
		t.Fatalf("expected null for missing key, got %T", v)
	}

	// getProperty with default should return default when missing (ensure no error from impl quirk)
	def := propertiesGetProperty([]interface{}{p, s("missing"), s("DEF")}).(*object.Object)
	if object.GoStringFromStringObject(def) != "DEF" {
		t.Fatalf("expected default DEF, got %q", object.GoStringFromStringObject(def))
	}

	// setProperty first time -> returns null, size increases
	if ret := PropertiesSetProperty([]interface{}{p, s("alpha"), s("one")}); ret != object.Null {
		t.Fatalf("expected null from first set, got %T", ret)
	}
	if sz := propertiesSize([]interface{}{p}).(int64); sz != 1 {
		t.Fatalf("size after first set expected 1, got %d", sz)
	}

	// getProperty returns value
	g := propertiesGetProperty([]interface{}{p, s("alpha")}).(*object.Object)
	if object.GoStringFromStringObject(g) != "one" {
		t.Fatalf("getProperty mismatch: expected 'one', got %q", object.GoStringFromStringObject(g))
	}

	// second set returns previous value
	prev := PropertiesSetProperty([]interface{}{p, s("alpha"), s("uno")}).(*object.Object)
	if object.GoStringFromStringObject(prev) != "one" {
		t.Fatalf("second set should return previous 'one', got %q", object.GoStringFromStringObject(prev))
	}

	// add another key to test toString ordering (case-insensitive sort)
	_ = PropertiesSetProperty([]interface{}{p, s("Beta"), s("BVAL")})
	// toString format: {alpha=uno, Beta=BVAL} with case-insensitive ordering -> "alpha" then "Beta"
	ts := propertiesToString([]interface{}{p}).(*object.Object)
	if s := object.GoStringFromStringObject(ts); s != "{alpha=uno, Beta=BVAL}" {
		t.Fatalf("toString mismatch: got %q", s)
	}

	// remove existing key: current impl returns null even if present; size decreases
	rem := propertiesRemove([]interface{}{p, s("alpha")})
	if rem != object.Null {
		t.Fatalf("remove expected to return null per current impl, got %T", rem)
	}
	if sz := propertiesSize([]interface{}{p}).(int64); sz != 1 {
		t.Fatalf("size after remove expected 1, got %d", sz)
	}
}

func TestProperties_Error_Paths(t *testing.T) {
	globals.InitStringPool()

	p := newPropertiesObj()
	propInit(t, p)

	// Non-object first param -> IllegalArgumentException
	if err := propertiesSize([]interface{}{int64(5)}); err == nil {
		t.Fatalf("expected error for non-object first param in size")
	} else {
		expectErrType(t, err, excNames.IllegalArgumentException)
	}

	// Missing map field (uninitialized) -> error
	raw := object.MakeEmptyObjectWithClassName(&types.ClassNameProperties)
	if err := propertiesSize([]interface{}{raw}); err == nil {
		t.Fatalf("expected error for missing map field in size")
	} else {
		expectErrType(t, err, excNames.IllegalArgumentException)
	}

	// setProperty with non-object key -> error
	if err := PropertiesSetProperty([]interface{}{p, int64(1), s("x")}); err == nil {
		t.Fatalf("expected error for non-object key in setProperty")
	} else {
		expectErrType(t, err, excNames.IllegalArgumentException)
	}

	// setProperty with non-object value -> error
	if err := PropertiesSetProperty([]interface{}{p, s("k"), int64(7)}); err == nil {
		t.Fatalf("expected error for non-object value in setProperty")
	} else {
		expectErrType(t, err, excNames.IllegalArgumentException)
	}

	// getProperty with non-object key -> error
	if err := propertiesGetProperty([]interface{}{p, int64(3)}); err == nil {
		t.Fatalf("expected error for non-object key in getProperty")
	} else {
		expectErrType(t, err, excNames.IllegalArgumentException)
	}

	// remove with non-object key -> error
	if err := propertiesRemove([]interface{}{p, int64(9)}); err == nil {
		t.Fatalf("expected error for non-object key in remove")
	} else {
		expectErrType(t, err, excNames.IllegalArgumentException)
	}
}

func makePropsTestCharset(name string) *object.Object {
	cls := "java/nio/charset/Charset"
	obj := object.MakeEmptyObjectWithClassName(&cls)
	obj.FieldTable["name"] = object.Field{Ftype: types.StringClassRef, Fvalue: object.StringObjectFromGoString(name)}
	return obj
}

func makePropsTestOutObj(buf *bytes.Buffer) *object.Object {
	cls := "java/io/OutputStream"
	obj := object.MakeEmptyObjectWithClassName(&cls)
	obj.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: buf}
	return obj
}

func makePropsTestInObj(data []byte) *object.Object {
	cls := "java/io/InputStream"
	obj := object.MakeEmptyObjectWithClassName(&cls)
	obj.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: bytes.NewReader(data)}
	return obj
}

func TestLoad_Util_Properties_NoTraps(t *testing.T) {
	saved := ghelpers.MethodSignatures
	defer func() { ghelpers.MethodSignatures = saved }()
	ghelpers.MethodSignatures = make(map[string]ghelpers.GMeth)

	Load_Util_Properties()

	trapPtr := reflect.ValueOf(ghelpers.TrapFunction).Pointer()
	for sig, gm := range ghelpers.MethodSignatures {
		if reflect.ValueOf(gm.GFunction).Pointer() == trapPtr {
			t.Fatalf("Properties signature %s still uses TrapFunction", sig)
		}
	}
}

func TestProperties_Defaults_PropertyNames_StringPropertyNames_List(t *testing.T) {
	globals.InitGlobals("test")

	defs := newPropertiesObj()
	propInit(t, defs)
	_ = PropertiesSetProperty([]interface{}{defs, s("defKey"), s("defVal")})
	_ = PropertiesSetProperty([]interface{}{defs, s("shared"), s("fromDef")})

	p := newPropertiesObj()
	if res := propertiesInitWithDefaults([]interface{}{p, defs}); res != nil {
		t.Fatalf("propertiesInitWithDefaults failed: %v", res)
	}
	_ = PropertiesSetProperty([]interface{}{p, s("ownKey"), s("ownVal")})
	_ = PropertiesSetProperty([]interface{}{p, s("shared"), s("fromOwn")})
	longVal := strings.Repeat("x", 50)
	_ = PropertiesSetProperty([]interface{}{p, s("longKey"), s(longVal)})

	// propertyNames() returns Enumeration with all merged keys
	enumObj := propertiesPropertyNames([]interface{}{p}).(*object.Object)
	items := enumObj.FieldTable["items"].Fvalue.([]any)
	if len(items) != 4 {
		t.Fatalf("expected 4 property names, got %d", len(items))
	}

	// stringPropertyNames() returns HashSet containing merged keys
	setObj := propertiesStringPropertyNames([]interface{}{p}).(*object.Object)
	if sz := hashmapSize([]interface{}{setObj}); sz != int64(4) {
		t.Fatalf("expected 4 stringPropertyNames, got %v", sz)
	}
	if has := hashsetContains([]interface{}{setObj, s("defKey")}); has != types.JavaBoolTrue {
		t.Fatalf("expected defKey in stringPropertyNames")
	}

	// list(PrintStream / PrintWriter) prints header, merged keys, and truncates values > 40 chars
	buf := new(bytes.Buffer)
	if res := propertiesList([]interface{}{p, makePropsTestOutObj(buf)}); res != nil {
		t.Fatalf("propertiesList failed: %v", res)
	}
	out := buf.String()
	if !strings.HasPrefix(out, "-- listing properties --\n") {
		t.Fatalf("missing list header: %q", out)
	}
	if !strings.Contains(out, "shared=fromOwn\n") || !strings.Contains(out, "defKey=defVal\n") {
		t.Fatalf("missing expected entries in list output: %q", out)
	}
	if !strings.Contains(out, "longKey="+strings.Repeat("x", 37)+"...\n") {
		t.Fatalf("expected longKey value to be truncated to 37+..., got: %q", out)
	}
}

func TestProperties_Load_Store_Save(t *testing.T) {
	globals.InitGlobals("test")

	// load(InputStream) with comments, line continuation, escapes, : and = separators
	propText := "# comment\n! another comment\nkey1 = val1\nkey2: val\\t2\\\n   continued\nkey\\=3 = \\u0041B\n"
	p1 := newPropertiesObj()
	propInit(t, p1)
	if res := propertiesLoadInputStream([]interface{}{p1, makePropsTestInObj([]byte(propText))}); res != nil {
		t.Fatalf("propertiesLoadInputStream failed: %v", res)
	}
	if got := object.GoStringFromStringObject(propertiesGetProperty([]interface{}{p1, s("key1")}).(*object.Object)); got != "val1" {
		t.Fatalf("key1 expected val1, got %q", got)
	}
	if got := object.GoStringFromStringObject(propertiesGetProperty([]interface{}{p1, s("key2")}).(*object.Object)); got != "val\t2continued" {
		t.Fatalf("key2 expected val\\t2continued, got %q", got)
	}
	if got := object.GoStringFromStringObject(propertiesGetProperty([]interface{}{p1, s("key=3")}).(*object.Object)); got != "AB" {
		t.Fatalf("key=3 expected AB, got %q", got)
	}

	// store(OutputStream, comment) and reload via load(Reader)
	outBuf := new(bytes.Buffer)
	if res := propertiesStoreOutputStream([]interface{}{p1, makePropsTestOutObj(outBuf), s("my header")}); res != nil {
		t.Fatalf("propertiesStoreOutputStream failed: %v", res)
	}
	if !strings.HasPrefix(outBuf.String(), "#my header\n") {
		t.Fatalf("expected header comment in stored output: %q", outBuf.String())
	}

	p2 := newPropertiesObj()
	propInit(t, p2)
	readerCls := "java/io/StringReader"
	readerObj := object.MakeEmptyObjectWithClassName(&readerCls)
	readerObj.FieldTable["str"] = object.Field{Ftype: types.StringClassRef, Fvalue: object.StringObjectFromGoString(outBuf.String())}
	if res := propertiesLoadReader([]interface{}{p2, readerObj}); res != nil {
		t.Fatalf("propertiesLoadReader failed: %v", res)
	}
	if got := object.GoStringFromStringObject(propertiesGetProperty([]interface{}{p2, s("key=3")}).(*object.Object)); got != "AB" {
		t.Fatalf("round-trip key=3 expected AB, got %q", got)
	}

	// store(Writer, comment) preserves unicode directly
	pUni := newPropertiesObj()
	propInit(t, pUni)
	_ = PropertiesSetProperty([]interface{}{pUni, s("drink"), s("café")})
	wBuf := new(bytes.Buffer)
	if res := propertiesStoreWriter([]interface{}{pUni, makePropsTestOutObj(wBuf), object.Null}); res != nil {
		t.Fatalf("propertiesStoreWriter failed: %v", res)
	}
	if !strings.Contains(wBuf.String(), "drink=café\n") {
		t.Fatalf("expected unescaped unicode in Writer output: %q", wBuf.String())
	}

	// save() swallows IOException (e.g., unsupported OutputStream)
	badOut := object.MakeEmptyObject()
	if res := propertiesSave([]interface{}{p1, badOut, s("c")}); res != nil {
		t.Fatalf("save() should swallow IOException, got %v", res)
	}
	// save() still throws NPE for null OutputStream
	expectErrType(t, propertiesSave([]interface{}{p1, object.Null, s("c")}), excNames.NullPointerException)
}

func TestProperties_Store_EscapesSupplementaryRunesAsUtf16Surrogates(t *testing.T) {
  got := escapePropertiesString("face 😀", false, true)
  if got != `face \uD83D\uDE00` {
    t.Fatalf("supplementary rune should be represented by UTF-16 surrogate escapes, got %q", got)
  }
}

func TestProperties_StoreToXML_And_LoadFromXML(t *testing.T) {
	globals.InitGlobals("test")

	p := newPropertiesObj()
	propInit(t, p)
	_ = PropertiesSetProperty([]interface{}{p, s("a"), s("1 & 2 < 3")})
	_ = PropertiesSetProperty([]interface{}{p, s("drink"), s("café")})

	// 1. storeToXML(OutputStream, String) -> UTF-8
	xmlBuf1 := new(bytes.Buffer)
	if res := propertiesStoreToXML([]interface{}{p, makePropsTestOutObj(xmlBuf1), s("xml comment")}); res != nil {
		t.Fatalf("propertiesStoreToXML failed: %v", res)
	}
	if !strings.Contains(xmlBuf1.String(), "<comment>xml comment</comment>") {
		t.Fatalf("missing XML comment: %q", xmlBuf1.String())
	}

	// Round-trip via loadFromXML
	pLoaded := newPropertiesObj()
	propInit(t, pLoaded)
	if res := propertiesLoadFromXML([]interface{}{pLoaded, makePropsTestInObj(xmlBuf1.Bytes())}); res != nil {
		t.Fatalf("propertiesLoadFromXML failed: %v", res)
	}
	if got := object.GoStringFromStringObject(propertiesGetProperty([]interface{}{pLoaded, s("a")}).(*object.Object)); got != "1 & 2 < 3" {
		t.Fatalf("XML round-trip 'a' mismatch: got %q", got)
	}
	if got := object.GoStringFromStringObject(propertiesGetProperty([]interface{}{pLoaded, s("drink")}).(*object.Object)); got != "café" {
		t.Fatalf("XML round-trip 'drink' mismatch: got %q", got)
	}

	// 2. storeToXML(OutputStream, String, String encoding)
	xmlBuf2 := new(bytes.Buffer)
	if res := propertiesStoreToXMLCharsetName([]interface{}{p, makePropsTestOutObj(xmlBuf2), object.Null, s("ISO-8859-1")}); res != nil {
		t.Fatalf("propertiesStoreToXMLCharsetName failed: %v", res)
	}
	pLoaded2 := newPropertiesObj()
	propInit(t, pLoaded2)
	if res := propertiesLoadFromXML([]interface{}{pLoaded2, makePropsTestInObj(xmlBuf2.Bytes())}); res != nil {
		t.Fatalf("loadFromXML ISO-8859-1 failed: %v", res)
	}
	if got := object.GoStringFromStringObject(propertiesGetProperty([]interface{}{pLoaded2, s("drink")}).(*object.Object)); got != "café" {
		t.Fatalf("ISO-8859-1 XML round-trip mismatch: got %q", got)
	}

	// 3. storeToXML(OutputStream, String, Charset)
	xmlBuf3 := new(bytes.Buffer)
	if res := propertiesStoreToXMLCharset([]interface{}{p, makePropsTestOutObj(xmlBuf3), s("cs"), makePropsTestCharset("UTF-8")}); res != nil {
		t.Fatalf("propertiesStoreToXMLCharset failed: %v", res)
	}
	if !strings.Contains(xmlBuf3.String(), `encoding="UTF-8"`) {
		t.Fatalf("expected UTF-8 encoding declaration, got %q", xmlBuf3.String())
	}

	// Error cases
	expectErrType(t, propertiesStoreToXMLCharsetName([]interface{}{p, makePropsTestOutObj(new(bytes.Buffer)), object.Null, s("NO-SUCH-CS")}), excNames.UnsupportedEncodingException)
	expectErrType(t, propertiesStoreToXMLCharset([]interface{}{p, makePropsTestOutObj(new(bytes.Buffer)), object.Null, object.Null}), excNames.NullPointerException)
	expectErrType(t, propertiesLoadFromXML([]interface{}{pLoaded, makePropsTestInObj([]byte("not xml"))}), excNames.IOException)
	expectErrType(t, propertiesLoadFromXML([]interface{}{pLoaded, object.Null}), excNames.NullPointerException)
}
