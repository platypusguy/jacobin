package javaNio

import (
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/statics"
	"jacobin/src/types"
	"testing"
)

func TestLoad_Nio_Charset_Charset_RegistersAllMethods(t *testing.T) {
	saved := ghelpers.MethodSignatures
	defer func() { ghelpers.MethodSignatures = saved }()
	ghelpers.MethodSignatures = make(map[string]ghelpers.GMeth)

	Load_Nio_Charset_Charset()

	checks := []struct {
		key   string
		slots int
	}{
		{"java/nio/charset/Charset.<clinit>()V", 0},
		{"java/nio/charset/Charset.aliases()Ljava/util/Set;", 0},
		{"java/nio/charset/Charset.availableCharsets()Ljava/util/SortedMap;", 0},
		{"java/nio/charset/Charset.canEncode()Z", 0},
		{"java/nio/charset/Charset.compareTo(Ljava/nio/charset/Charset;)I", 1},
		{"java/nio/charset/Charset.contains(Ljava/nio/charset/Charset;)Z", 1},
		{"java/nio/charset/Charset.decode(Ljava/nio/ByteBuffer;)Ljava/nio/CharBuffer;", 1},
		{"java/nio/charset/Charset.defaultCharset()Ljava/nio/charset/Charset;", 0},
		{"java/nio/charset/Charset.displayName()Ljava/lang/String;", 0},
		{"java/nio/charset/Charset.displayName(Ljava/util/Locale;)Ljava/lang/String;", 1},
		{"java/nio/charset/Charset.encode(Ljava/lang/String;)Ljava/nio/ByteBuffer;", 1},
		{"java/nio/charset/Charset.encode(Ljava/nio/CharBuffer;)Ljava/nio/ByteBuffer;", 1},
		{"java/nio/charset/Charset.equals(Ljava/lang/Object;)Z", 1},
		{"java/nio/charset/Charset.forName(Ljava/lang/String;)Ljava/nio/charset/Charset;", 1},
		{"java/nio/charset/Charset.hashCode()I", 0},
		{"java/nio/charset/Charset.isRegistered()Z", 0},
		{"java/nio/charset/Charset.isSupported(Ljava/lang/String;)Z", 1},
		{"java/nio/charset/Charset.name()Ljava/lang/String;", 0},
		{"java/nio/charset/Charset.newDecoder()Ljava/nio/charset/CharsetDecoder;", 0},
		{"java/nio/charset/Charset.newEncoder()Ljava/nio/charset/CharsetEncoder;", 0},
		{"java/nio/charset/Charset.toString()Ljava/lang/String;", 0},
		{"java/nio/charset/StandardCharsets.<clinit>()V", 0},
	}

	if len(ghelpers.MethodSignatures) != len(checks) {
		t.Fatalf("expected %d registered methods, got %d", len(checks), len(ghelpers.MethodSignatures))
	}

	for _, c := range checks {
		gm, ok := ghelpers.MethodSignatures[c.key]
		if !ok {
			t.Fatalf("missing MethodSignatures entry for %s", c.key)
		}
		if gm.ParamSlots != c.slots {
			t.Fatalf("%s ParamSlots expected %d, got %d", c.key, c.slots, gm.ParamSlots)
		}
		if gm.GFunction == nil {
			t.Fatalf("%s GFunction expected non-nil", c.key)
		}
	}
}

func TestStandardCharsetsAndCharsetBasics(t *testing.T) {
	globals.InitGlobals("test")
	standardCharsetsInited = false
	charsetClinit(nil)

	utf8 := statics.GetStaticValue(standardCharsetsClassName, "UTF_8").(*object.Object)
	if utf8 == nil {
		t.Fatalf("StandardCharsets.UTF_8 not initialized")
	}
	nameObj := charsetName([]any{utf8}).(*object.Object)
	if got := object.GoStringFromStringObject(nameObj); got != "UTF-8" {
		t.Fatalf("expected UTF-8, got %q", got)
	}

	iso := charsetForName([]any{object.StringObjectFromGoString("latin1")}).(*object.Object)
	if got := object.GoStringFromStringObject(charsetName([]any{iso}).(*object.Object)); got != "ISO-8859-1" {
		t.Fatalf("expected ISO-8859-1, got %q", got)
	}

	if charsetIsSupported([]any{object.StringObjectFromGoString("utf-8")}) != types.JavaBoolTrue {
		t.Fatalf("expected utf-8 to be supported")
	}
	if charsetIsSupported([]any{object.StringObjectFromGoString("no-such-charset")}) != types.JavaBoolFalse {
		t.Fatalf("expected unknown charset to be unsupported")
	}
	if charsetEquals([]any{utf8, charsetDefaultCharset(nil)}) != types.JavaBoolTrue {
		t.Fatalf("expected UTF_8 to equal defaultCharset()")
	}
}
