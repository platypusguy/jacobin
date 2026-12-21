/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2025 by  the Jacobin Authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0)  Consult jacobin.org.
 */

package javaUtil

import (
	"container/list"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/stringPool"
	"jacobin/src/types"
	"reflect"
	"strings"
	"testing"
)

func TestList_LoadSignaturesNotTrapped(t *testing.T) {
	globals.InitStringPool()
	Load_Util_List()

	trapPtr := reflect.ValueOf(ghelpers.TrapFunction).Pointer()
	expected := []string{
		"java/util/List.<clinit>()V",
		"java/util/List.add(ILjava/lang/Object;)V",
		"java/util/List.add(Ljava/lang/Object;)Z",
		"java/util/List.addAll(ILjava/util/Collection;)Z",
		"java/util/List.addAll(Ljava/util/Collection;)Z",
		"java/util/List.addFirst(Ljava/lang/Object;)V",
		"java/util/List.addLast(Ljava/lang/Object;)V",
		"java/util/List.clear()V",
		"java/util/List.contains(Ljava/lang/Object;)Z",
		"java/util/List.containsAll(Ljava/util/Collection;)Z",
		"java/util/List.copyOf(Ljava/util/Collection;)Ljava/util/List;",
		"java/util/List.equals(Ljava/lang/Object;)Z",
		"java/util/List.forEach(Ljava/util/function/Consumer;)V",
		"java/util/List.get(I)Ljava/lang/Object;",
		"java/util/List.getFirst()Ljava/lang/Object;",
		"java/util/List.getLast()Ljava/lang/Object;",
		"java/util/List.hashCode()I",
		"java/util/List.indexOf(Ljava/lang/Object;)I",
		"java/util/List.isEmpty()Z",
		"java/util/List.iterator()Ljava/util/Iterator;",
		"java/util/List.lastIndexOf(Ljava/lang/Object;)I",
		"java/util/List.listIterator()Ljava/util/ListIterator;",
		"java/util/List.listIterator(I)Ljava/util/ListIterator;",
		"java/util/List.of()Ljava/util/List;",
		"java/util/List.of(Ljava/lang/Object;)Ljava/util/List;",
		"java/util/List.of(Ljava/lang/Object;Ljava/lang/Object;)Ljava/util/List;",
		"java/util/List.of(Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;)Ljava/util/List;",
		"java/util/List.of(Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;)Ljava/util/List;",
		"java/util/List.of(Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;)Ljava/util/List;",
		"java/util/List.of(Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;)Ljava/util/List;",
		"java/util/List.of(Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;)Ljava/util/List;",
		"java/util/List.of(Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;)Ljava/util/List;",
		"java/util/List.of(Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;)Ljava/util/List;",
		"java/util/List.of(Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;)Ljava/util/List;",
		"java/util/List.of([Ljava/lang/Object;)Ljava/util/List;",
		"java/util/List.remove(I)Ljava/lang/Object;",
		"java/util/List.remove(Ljava/lang/Object;)Z",
		"java/util/List.removeAll(Ljava/util/Collection;)Z",
		"java/util/List.removeFirst()Ljava/lang/Object;",
		"java/util/List.removeLast()Ljava/lang/Object;",
		"java/util/List.replaceAll(Ljava/util/function/UnaryOperator;)V",
		"java/util/List.retainAll(Ljava/util/Collection;)Z",
		"java/util/List.reversed()Ljava/util/List;",
		"java/util/List.set(ILjava/lang/Object;)Ljava/lang/Object;",
		"java/util/List.size()I",
		"java/util/List.sort(Ljava/util/Comparator;)V",
		"java/util/List.spliterator()Ljava/util/Spliterator;",
		"java/util/List.subList(II)Ljava/util/List;",
		"java/util/List.toArray()[Ljava/lang/Object;",
		"java/util/List.toArray([Ljava/lang/Object;)[Ljava/lang/Object;",
	}

	for _, sig := range expected {
		gm, ok := ghelpers.MethodSignatures[sig]
		if !ok {
			t.Errorf("missing MethodSignatures entry: %s", sig)
			continue
		}
		if gm.GFunction == nil {
			t.Errorf("nil GFunction for %s", sig)
			continue
		}
		if reflect.ValueOf(gm.GFunction).Pointer() == trapPtr {
			t.Errorf("signature %s is still trapped", sig)
		}
	}
}

func makeTestLinkedList(elems ...interface{}) *object.Object {
	llClass := "java/util/LinkedList"
	obj := object.MakeEmptyObjectWithClassName(&llClass)
	l := list.New()
	for _, e := range elems {
		l.PushBack(e)
	}
	obj.FieldTable["value"] = object.Field{Ftype: types.LinkedList, Fvalue: l}
	return obj
}

func makeTestVector(elems ...interface{}) *object.Object {
	vecClass := "java/util/Vector"
	obj := object.MakeEmptyObjectWithClassName(&vecClass)
	cp := make([]interface{}, len(elems))
	copy(cp, elems)
	obj.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: cp}
	return obj
}

func TestList_Of(t *testing.T) {
	globals.InitStringPool()

	// List.of()
	res := listOf([]interface{}{})
	listObj, ok := res.(*object.Object)
	if !ok {
		t.Fatalf("expected *object.Object, got %T", res)
	}
	if className := object.GoStringFromStringPoolIndex(listObj.KlassName); className != "java/util/ArrayList" {
		t.Errorf("expected className java/util/ArrayList, got %s", className)
	}
	al, err := GetArrayListFromObject(listObj)
	if err != nil {
		t.Fatalf("getArrayListFromObject failed: %v", err)
	}
	if len(al) != 0 {
		t.Errorf("expected size 0, got %d", len(al))
	}

	// List.of(e1, e2)
	e1 := object.StringObjectFromGoString("one")
	e2 := object.StringObjectFromGoString("two")
	res = listOf([]interface{}{e1, e2})
	listObj = res.(*object.Object)
	al, _ = GetArrayListFromObject(listObj)
	if len(al) != 2 {
		t.Errorf("expected size 2, got %d", len(al))
	}
	if al[0] != e1 || al[1] != e2 {
		t.Errorf("elements mismatch")
	}

	// List.of(null) should return ghelpers.GErrBlk (NullPointerException)
	res = listOf([]interface{}{nil})
	if _, ok := res.(*ghelpers.GErrBlk); !ok {
		t.Errorf("expected *ghelpers.GErrBlk for null element, got %T", res)
	}
}

func TestList_OfVarargs(t *testing.T) {
	globals.InitStringPool()

	e1 := object.StringObjectFromGoString("one")
	e2 := object.StringObjectFromGoString("two")

	// Create a Java array object [Ljava/lang/Object;
	arrayObj := object.Make1DimRefArray("java/lang/Object;", 2)
	rawArray := arrayObj.FieldTable["value"].Fvalue.([]*object.Object)
	rawArray[0] = e1
	rawArray[1] = e2

	res := listOfVarargs([]interface{}{arrayObj})
	listObj, ok := res.(*object.Object)
	if !ok {
		t.Fatalf("expected *object.Object, got %T", res)
	}
	al, _ := GetArrayListFromObject(listObj)
	if len(al) != 2 {
		t.Errorf("expected size 2, got %d", len(al))
	}
	if al[0] != e1 || al[1] != e2 {
		t.Errorf("elements mismatch")
	}
}

func TestList_Iterator(t *testing.T) {
	globals.InitStringPool()

	e1 := object.StringObjectFromGoString("one")
	e2 := object.StringObjectFromGoString("two")
	listObj := listOf([]interface{}{e1, e2}).(*object.Object)

	// Get iterator
	res := listIterator([]interface{}{listObj})
	iterObj, ok := res.(*object.Object)
	if !ok {
		t.Fatalf("expected *object.Object from listIterator, got %T", res)
	}

	// Test iterator
	if iteratorHasNext([]interface{}{iterObj}) != types.JavaBoolTrue {
		t.Error("expected hasNext to be true")
	}
	if next := iteratorNext([]interface{}{iterObj}); next != e1 {
		t.Errorf("expected 'one', got %v", next)
	}
	if iteratorHasNext([]interface{}{iterObj}) != types.JavaBoolTrue {
		t.Error("expected hasNext to be true")
	}
	if next := iteratorNext([]interface{}{iterObj}); next != e2 {
		t.Errorf("expected 'two', got %v", next)
	}
	if iteratorHasNext([]interface{}{iterObj}) != types.JavaBoolFalse {
		t.Error("expected hasNext to be false")
	}
}

func TestList_ListIterator(t *testing.T) {
	globals.InitStringPool()

	e1 := object.StringObjectFromGoString("one")
	e2 := object.StringObjectFromGoString("two")
	listObj := listOf([]interface{}{e1, e2}).(*object.Object)

	// List.listIterator()
	res := listListIterator([]interface{}{listObj})
	iterObj, ok := res.(*object.Object)
	if !ok {
		t.Fatalf("expected *object.Object from listListIterator, got %T", res)
	}

	if listiteratorHasNext([]interface{}{iterObj}) != types.JavaBoolTrue {
		t.Error("expected hasNext to be true")
	}
	if next := listiteratorNext([]interface{}{iterObj}); next != e1 {
		t.Errorf("expected 'one', got %v", next)
	}

	// List.listIterator(1)
	res = listListIteratorWithIndex([]interface{}{listObj, int64(1)})
	iterObj = res.(*object.Object)
	if next := listiteratorNext([]interface{}{iterObj}); next != e2 {
		t.Errorf("expected 'two', got %v", next)
	}
}

func TestList_CoreOperationsAcrossImplementations(t *testing.T) {
	globals.InitStringPool()

	makeLists := []struct {
		name string
		make func() *object.Object
	}{
		{"ArrayList", func() *object.Object { return listOf([]interface{}{}).(*object.Object) }},
		{"LinkedList", func() *object.Object { return makeTestLinkedList() }},
		{"Vector", func() *object.Object { return makeTestVector() }},
	}

	for _, tc := range makeLists {
		t.Run(tc.name, func(t *testing.T) {
			l := tc.make()
			a := object.StringObjectFromGoString("a")
			b := object.StringObjectFromGoString("b")
			c := object.StringObjectFromGoString("c")
			bDup := object.StringObjectFromGoString("b")

			if listIsEmpty([]interface{}{l}) != types.JavaBoolTrue {
				t.Fatalf("expected empty list")
			}
			if listSize([]interface{}{l}).(int64) != 0 {
				t.Fatalf("expected size 0")
			}

			// add(E), add(int, E)
			if listAdd([]interface{}{l, a}) != types.JavaBoolTrue {
				t.Fatalf("expected add to return true")
			}
			if listAdd([]interface{}{l, c}) != types.JavaBoolTrue {
				t.Fatalf("expected add to return true")
			}
			if res := listAddAtIndex([]interface{}{l, int64(1), b}); res != nil {
				t.Fatalf("addAtIndex failed: %v", res)
			}
			if listAdd([]interface{}{l, bDup}) != types.JavaBoolTrue {
				t.Fatalf("expected add dup to return true")
			}
			// Now: [a, b, c, b]
			if listSize([]interface{}{l}).(int64) != 4 {
				t.Fatalf("expected size 4, got %v", listSize([]interface{}{l}))
			}
			if listIsEmpty([]interface{}{l}) != types.JavaBoolFalse {
				t.Fatalf("expected non-empty list")
			}

			// get, indexOf, lastIndexOf, contains
			if got := listGet([]interface{}{l, int64(1)}); !object.EqualStringObjects(got.(*object.Object), b) {
				t.Fatalf("expected 'b' at index 1")
			}
			if idx := listIndexOf([]interface{}{l, object.StringObjectFromGoString("b")}).(int64); idx != 1 {
				t.Fatalf("expected indexOf('b') == 1, got %d", idx)
			}
			if idx := listLastIndexOf([]interface{}{l, object.StringObjectFromGoString("b")}).(int64); idx != 3 {
				t.Fatalf("expected lastIndexOf('b') == 3, got %d", idx)
			}
			if listContains([]interface{}{l, object.StringObjectFromGoString("c")}) != types.JavaBoolTrue {
				t.Fatalf("expected contains('c') == true")
			}
			if listContains([]interface{}{l, object.StringObjectFromGoString("z")}) != types.JavaBoolFalse {
				t.Fatalf("expected contains('z') == false")
			}

			// set
			d := object.StringObjectFromGoString("d")
			old := listSet([]interface{}{l, int64(2), d})
			if !object.EqualStringObjects(old.(*object.Object), c) {
				t.Fatalf("expected old value 'c'")
			}
			if got := listGet([]interface{}{l, int64(2)}); !object.EqualStringObjects(got.(*object.Object), d) {
				t.Fatalf("expected 'd' at index 2")
			}

			// remove(Object) removes first occurrence of "b"
			if listRemoveObject([]interface{}{l, object.StringObjectFromGoString("b")}) != types.JavaBoolTrue {
				t.Fatalf("expected remove('b') == true")
			}
			// Now: [a, d, b]
			if listRemoveObject([]interface{}{l, object.StringObjectFromGoString("missing")}) != types.JavaBoolFalse {
				t.Fatalf("expected remove('missing') == false")
			}

			// remove(int)
			removed := listRemoveAtIndex([]interface{}{l, int64(1)})
			if !object.EqualStringObjects(removed.(*object.Object), d) {
				t.Fatalf("expected removed 'd'")
			}
			// Now: [a, b]
			if listSize([]interface{}{l}).(int64) != 2 {
				t.Fatalf("expected size 2, got %v", listSize([]interface{}{l}))
			}

			// Out of bounds errors
			if errBlk, ok := listGet([]interface{}{l, int64(5)}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IndexOutOfBoundsException {
				t.Fatalf("expected IndexOutOfBoundsException for get(5)")
			}
			if errBlk, ok := listSet([]interface{}{l, int64(-1), a}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IndexOutOfBoundsException {
				t.Fatalf("expected IndexOutOfBoundsException for set(-1)")
			}
			if errBlk, ok := listAddAtIndex([]interface{}{l, int64(3), a}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IndexOutOfBoundsException {
				t.Fatalf("expected IndexOutOfBoundsException for add(3, a)")
			}
			if errBlk, ok := listRemoveAtIndex([]interface{}{l, int64(2)}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IndexOutOfBoundsException {
				t.Fatalf("expected IndexOutOfBoundsException for remove(2)")
			}

			// clear
			if res := listClear([]interface{}{l}); res != nil {
				t.Fatalf("clear failed: %v", res)
			}
			if listSize([]interface{}{l}).(int64) != 0 || listIsEmpty([]interface{}{l}) != types.JavaBoolTrue {
				t.Fatalf("expected empty list after clear")
			}
		})
	}
}

func TestList_BulkOperationsAndCopyOf(t *testing.T) {
	globals.InitStringPool()

	s1 := object.StringObjectFromGoString("one")
	s2 := object.StringObjectFromGoString("two")
	s3 := object.StringObjectFromGoString("three")
	s4 := object.StringObjectFromGoString("four")

	base := listOf([]interface{}{s1, s2}).(*object.Object)
	extra := makeTestLinkedList(s3, s4)

	// addAll(Collection)
	if listAddAll([]interface{}{base, extra}) != types.JavaBoolTrue {
		t.Fatalf("expected addAll to return true")
	}
	if listSize([]interface{}{base}).(int64) != 4 {
		t.Fatalf("expected size 4, got %v", listSize([]interface{}{base}))
	}

	// addAll with empty collection returns false
	empty := listOf([]interface{}{}).(*object.Object)
	if listAddAll([]interface{}{base, empty}) != types.JavaBoolFalse {
		t.Fatalf("expected addAll(empty) to return false")
	}

	// addAll(index, Collection)
	mid := listOf([]interface{}{object.StringObjectFromGoString("mid")}).(*object.Object)
	if listAddAllAtIndex([]interface{}{base, int64(1), mid}) != types.JavaBoolTrue {
		t.Fatalf("expected addAllAtIndex to return true")
	}
	if got := listGet([]interface{}{base, int64(1)}); object.GoStringFromStringObject(got.(*object.Object)) != "mid" {
		t.Fatalf("expected 'mid' at index 1")
	}

	// containsAll
	sub := listOf([]interface{}{object.StringObjectFromGoString("one"), object.StringObjectFromGoString("four")}).(*object.Object)
	if listContainsAll([]interface{}{base, sub}) != types.JavaBoolTrue {
		t.Fatalf("expected containsAll to be true")
	}
	missing := listOf([]interface{}{object.StringObjectFromGoString("one"), object.StringObjectFromGoString("nope")}).(*object.Object)
	if listContainsAll([]interface{}{base, missing}) != types.JavaBoolFalse {
		t.Fatalf("expected containsAll to be false")
	}

	// removeAll
	toRemove := listOf([]interface{}{object.StringObjectFromGoString("mid"), object.StringObjectFromGoString("four")}).(*object.Object)
	if listRemoveAll([]interface{}{base, toRemove}) != types.JavaBoolTrue {
		t.Fatalf("expected removeAll to return true")
	}
	if listSize([]interface{}{base}).(int64) != 3 {
		t.Fatalf("expected size 3 after removeAll, got %v", listSize([]interface{}{base}))
	}
	if listRemoveAll([]interface{}{base, toRemove}) != types.JavaBoolFalse {
		t.Fatalf("expected second removeAll to return false")
	}

	// retainAll
	toRetain := listOf([]interface{}{object.StringObjectFromGoString("one"), object.StringObjectFromGoString("three")}).(*object.Object)
	if listRetainAll([]interface{}{base, toRetain}) != types.JavaBoolTrue {
		t.Fatalf("expected retainAll to return true")
	}
	if listSize([]interface{}{base}).(int64) != 2 {
		t.Fatalf("expected size 2 after retainAll, got %v", listSize([]interface{}{base}))
	}
	if listRetainAll([]interface{}{base, toRetain}) != types.JavaBoolFalse {
		t.Fatalf("expected second retainAll to return false")
	}

	// copyOf
	copiedRes := listCopyOf([]interface{}{base})
	copiedObj, ok := copiedRes.(*object.Object)
	if !ok {
		t.Fatalf("expected *object.Object from copyOf, got %T", copiedRes)
	}
	if listEquals([]interface{}{base, copiedObj}) != types.JavaBoolTrue {
		t.Fatalf("expected copied list to equal base")
	}
	// Null collection -> NPE
	if errBlk, ok := listCopyOf([]interface{}{object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for copyOf(null)")
	}
	// Collection containing null -> NPE
	withNull := makeTestLinkedList(s1, object.Null)
	if errBlk, ok := listCopyOf([]interface{}{withNull}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for copyOf with null element")
	}
	// Null collection for addAll/containsAll/removeAll/retainAll -> NPE
	for _, fn := range []func([]interface{}) interface{}{listAddAll, listContainsAll, listRemoveAll, listRetainAll} {
		if errBlk, ok := fn([]interface{}{base, object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
			t.Fatalf("expected NPE for null collection")
		}
	}
}

func TestList_EqualsAndHashCode(t *testing.T) {
	globals.InitStringPool()

	a1 := listOf([]interface{}{object.StringObjectFromGoString("a"), object.StringObjectFromGoString("b")}).(*object.Object)
	a2 := makeTestLinkedList(object.StringObjectFromGoString("a"), object.StringObjectFromGoString("b"))
	a3 := listOf([]interface{}{object.StringObjectFromGoString("b"), object.StringObjectFromGoString("a")}).(*object.Object)

	if listEquals([]interface{}{a1, a1}) != types.JavaBoolTrue {
		t.Fatalf("expected self equals true")
	}
	if listEquals([]interface{}{a1, a2}) != types.JavaBoolTrue {
		t.Fatalf("expected ArrayList equal to LinkedList with same elements")
	}
	if listEquals([]interface{}{a1, a3}) != types.JavaBoolFalse {
		t.Fatalf("expected different order not equal")
	}
	if listEquals([]interface{}{a1, object.Null}) != types.JavaBoolFalse {
		t.Fatalf("expected equals(null) false")
	}
	if listEquals([]interface{}{a1, object.StringObjectFromGoString("not-a-list")}) != types.JavaBoolFalse {
		t.Fatalf("expected equals(String) false")
	}

	h1 := listHashCode([]interface{}{a1}).(int64)
	h2 := listHashCode([]interface{}{a2}).(int64)
	if h1 != h2 {
		t.Fatalf("expected equal lists to have equal hashCode: %d vs %d", h1, h2)
	}
	// Java List.hashCode() for ["a", "b"]: 31*(31*1 + 97) + 98 = 31*128 + 98 = 4066
	if h1 != 4066 {
		t.Fatalf("expected hashCode 4066 for [\"a\", \"b\"], got %d", h1)
	}

	empty := listOf([]interface{}{}).(*object.Object)
	if hEmpty := listHashCode([]interface{}{empty}).(int64); hEmpty != 1 {
		t.Fatalf("expected empty list hashCode 1, got %d", hEmpty)
	}
}

func TestList_SubListAndToArray(t *testing.T) {
	globals.InitStringPool()
	stringPool.PreloadArrayClassesToStringPool()

	s0 := object.StringObjectFromGoString("zero")
	s1 := object.StringObjectFromGoString("one")
	s2 := object.StringObjectFromGoString("two")
	s3 := object.StringObjectFromGoString("three")
	l := listOf([]interface{}{s0, s1, s2, s3}).(*object.Object)

	// subList(1, 3) -> ["one", "two"]
	subObj := listSubList([]interface{}{l, int64(1), int64(3)}).(*object.Object)
	if listSize([]interface{}{subObj}).(int64) != 2 {
		t.Fatalf("expected subList size 2")
	}
	if object.GoStringFromStringObject(listGet([]interface{}{subObj, int64(0)}).(*object.Object)) != "one" ||
		object.GoStringFromStringObject(listGet([]interface{}{subObj, int64(1)}).(*object.Object)) != "two" {
		t.Fatalf("subList contents mismatch")
	}

	// subList error cases
	if errBlk, ok := listSubList([]interface{}{l, int64(-1), int64(2)}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IndexOutOfBoundsException {
		t.Fatalf("expected IndexOutOfBoundsException for negative fromIndex")
	}
	if errBlk, ok := listSubList([]interface{}{l, int64(1), int64(5)}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IndexOutOfBoundsException {
		t.Fatalf("expected IndexOutOfBoundsException for toIndex > size")
	}
	if errBlk, ok := listSubList([]interface{}{l, int64(3), int64(1)}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("expected IllegalArgumentException for fromIndex > toIndex")
	}

	// toArray()
	arrObj := listToArray([]interface{}{subObj}).(*object.Object)
	raw := arrObj.FieldTable["value"].Fvalue.([]*object.Object)
	if len(raw) != 2 || !object.EqualStringObjects(raw[0], s1) || !object.EqualStringObjects(raw[1], s2) {
		t.Fatalf("toArray() mismatch")
	}

	// toArray(T[]) smaller array allocates new array of target type
	smallArr := object.Make1DimRefArray("java/lang/String;", 1)
	resSmall := listToArrayTyped([]interface{}{subObj, smallArr}).(*object.Object)
	if resSmall == smallArr {
		t.Fatalf("expected new array when target is smaller")
	}
	rawSmall := resSmall.FieldTable["value"].Fvalue.([]*object.Object)
	if len(rawSmall) != 2 || !object.EqualStringObjects(rawSmall[0], s1) || !object.EqualStringObjects(rawSmall[1], s2) {
		t.Fatalf("toArray(small) contents mismatch")
	}

	// toArray(T[]) larger array fills in place and sets sentinel null
	largeArr := object.Make1DimRefArray("java/lang/String;", 3)
	largeRaw := largeArr.FieldTable["value"].Fvalue.([]*object.Object)
	largeRaw[2] = s3
	resLarge := listToArrayTyped([]interface{}{subObj, largeArr}).(*object.Object)
	if resLarge != largeArr {
		t.Fatalf("expected same array returned when target is larger")
	}
	if !object.EqualStringObjects(largeRaw[0], s1) || !object.EqualStringObjects(largeRaw[1], s2) || !object.IsNull(largeRaw[2]) {
		t.Fatalf("toArray(large) contents or null terminator mismatch")
	}

	// toArray(null) -> NPE
	if errBlk, ok := listToArrayTyped([]interface{}{subObj, object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for toArray(null)")
	}
}

func TestList_FunctionalSortAndSpliterator(t *testing.T) {
	globals.InitStringPool()
	g := globals.GetGlobalRef()
	prevInvoke := g.FuncInvokeGFunction
	g.FuncInvokeGFunction = ghelpers.Invoke
	defer func() { g.FuncInvokeGFunction = prevInvoke }()

	s1 := object.StringObjectFromGoString("cherry")
	s2 := object.StringObjectFromGoString("apple")
	s3 := object.StringObjectFromGoString("banana")
	l := listOf([]interface{}{s1, s2, s3}).(*object.Object)

	// forEach with null consumer -> NPE
	if errBlk, ok := listForEach([]interface{}{l, object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for forEach(null)")
	}

	// forEach with custom GFunction Consumer
	consumerClass := "test/ListTestConsumer"
	var visited []string
	ghelpers.MethodSignatures[consumerClass+".accept(Ljava/lang/Object;)V"] = ghelpers.GMeth{
		ParamSlots: 1,
		GFunction: func(params []interface{}) interface{} {
			visited = append(visited, object.GoStringFromStringObject(params[1].(*object.Object)))
			return nil
		},
	}
	defer delete(ghelpers.MethodSignatures, consumerClass+".accept(Ljava/lang/Object;)V")

	consumerObj := object.MakeEmptyObjectWithClassName(&consumerClass)
	if res := listForEach([]interface{}{l, consumerObj}); res != nil {
		t.Fatalf("forEach failed: %v", res)
	}
	if len(visited) != 3 || visited[0] != "cherry" || visited[1] != "apple" || visited[2] != "banana" {
		t.Fatalf("unexpected forEach order: %v", visited)
	}

	// replaceAll with null operator -> NPE
	if errBlk, ok := listReplaceAll([]interface{}{l, object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for replaceAll(null)")
	}

	// replaceAll with custom GFunction UnaryOperator (toUpperCase)
	opClass := "test/ListTestUnaryOp"
	ghelpers.MethodSignatures[opClass+".apply(Ljava/lang/Object;)Ljava/lang/Object;"] = ghelpers.GMeth{
		ParamSlots: 1,
		GFunction: func(params []interface{}) interface{} {
			str := object.GoStringFromStringObject(params[1].(*object.Object))
			return object.StringObjectFromGoString(strings.ToUpper(str))
		},
	}
	defer delete(ghelpers.MethodSignatures, opClass+".apply(Ljava/lang/Object;)Ljava/lang/Object;")

	opObj := object.MakeEmptyObjectWithClassName(&opClass)
	if res := listReplaceAll([]interface{}{l, opObj}); res != nil {
		t.Fatalf("replaceAll failed: %v", res)
	}
	if object.GoStringFromStringObject(listGet([]interface{}{l, int64(0)}).(*object.Object)) != "CHERRY" {
		t.Fatalf("expected CHERRY at index 0 after replaceAll")
	}

	// sort with null comparator (natural order)
	if res := listSort([]interface{}{l, object.Null}); res != nil {
		t.Fatalf("sort(null) failed: %v", res)
	}
	if object.GoStringFromStringObject(listGet([]interface{}{l, int64(0)}).(*object.Object)) != "APPLE" ||
		object.GoStringFromStringObject(listGet([]interface{}{l, int64(1)}).(*object.Object)) != "BANANA" ||
		object.GoStringFromStringObject(listGet([]interface{}{l, int64(2)}).(*object.Object)) != "CHERRY" {
		t.Fatalf("natural sort order mismatch")
	}

	// sort with custom reverse Comparator
	compClass := "test/ListReverseComparator"
	ghelpers.MethodSignatures[compClass+".compare(Ljava/lang/Object;Ljava/lang/Object;)I"] = ghelpers.GMeth{
		ParamSlots: 2,
		GFunction: func(params []interface{}) interface{} {
			a := object.GoStringFromStringObject(params[1].(*object.Object))
			b := object.GoStringFromStringObject(params[2].(*object.Object))
			if a > b {
				return int64(-1)
			}
			if a < b {
				return int64(1)
			}
			return int64(0)
		},
	}
	defer delete(ghelpers.MethodSignatures, compClass+".compare(Ljava/lang/Object;Ljava/lang/Object;)I")

	compObj := object.MakeEmptyObjectWithClassName(&compClass)
	if res := listSort([]interface{}{l, compObj}); res != nil {
		t.Fatalf("sort(comparator) failed: %v", res)
	}
	if object.GoStringFromStringObject(listGet([]interface{}{l, int64(0)}).(*object.Object)) != "CHERRY" ||
		object.GoStringFromStringObject(listGet([]interface{}{l, int64(1)}).(*object.Object)) != "BANANA" ||
		object.GoStringFromStringObject(listGet([]interface{}{l, int64(2)}).(*object.Object)) != "APPLE" {
		t.Fatalf("reverse comparator sort order mismatch")
	}

	// spliterator
	spRes := listSpliterator([]interface{}{l})
	spObj, ok := spRes.(*object.Object)
	if !ok {
		t.Fatalf("expected *object.Object from spliterator, got %T", spRes)
	}
	if cn := object.GoStringFromStringPoolIndex(spObj.KlassName); cn != "java/util/Spliterator" {
		t.Fatalf("expected java/util/Spliterator, got %s", cn)
	}
	if spObj.FieldTable["index"].Fvalue.(int64) != 0 || spObj.FieldTable["fence"].Fvalue.(int64) != 3 {
		t.Fatalf("unexpected spliterator bounds")
	}
}

func TestList_SequencedCollectionMethods(t *testing.T) {
	globals.InitStringPool()

	l := listOf([]interface{}{}).(*object.Object)
	a := object.StringObjectFromGoString("a")
	b := object.StringObjectFromGoString("b")
	c := object.StringObjectFromGoString("c")

	// Empty list errors
	for _, fn := range []func([]interface{}) interface{}{listGetFirst, listGetLast, listRemoveFirst, listRemoveLast} {
		if errBlk, ok := fn([]interface{}{l}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NoSuchElementException {
			t.Fatalf("expected NoSuchElementException on empty list")
		}
	}

	// addFirst / addLast
	listAddLast([]interface{}{l, b})
	listAddFirst([]interface{}{l, a})
	listAddLast([]interface{}{l, c})
	// Now: [a, b, c]

	if !object.EqualStringObjects(listGetFirst([]interface{}{l}).(*object.Object), a) {
		t.Fatalf("expected getFirst == 'a'")
	}
	if !object.EqualStringObjects(listGetLast([]interface{}{l}).(*object.Object), c) {
		t.Fatalf("expected getLast == 'c'")
	}

	// reversed()
	rev := listReversed([]interface{}{l}).(*object.Object)
	if object.GoStringFromStringObject(listGet([]interface{}{rev, int64(0)}).(*object.Object)) != "c" ||
		object.GoStringFromStringObject(listGet([]interface{}{rev, int64(1)}).(*object.Object)) != "b" ||
		object.GoStringFromStringObject(listGet([]interface{}{rev, int64(2)}).(*object.Object)) != "a" {
		t.Fatalf("reversed order mismatch")
	}

	// removeFirst / removeLast
	if !object.EqualStringObjects(listRemoveFirst([]interface{}{l}).(*object.Object), a) {
		t.Fatalf("expected removeFirst == 'a'")
	}
	if !object.EqualStringObjects(listRemoveLast([]interface{}{l}).(*object.Object), c) {
		t.Fatalf("expected removeLast == 'c'")
	}
	if listSize([]interface{}{l}).(int64) != 1 || !object.EqualStringObjects(listGetFirst([]interface{}{l}).(*object.Object), b) {
		t.Fatalf("expected single remaining element 'b'")
	}
}
