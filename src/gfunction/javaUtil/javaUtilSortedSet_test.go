/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin Authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0)  Consult jacobin.org.
 */

package javaUtil

import (
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"
	"testing"
)

func TestSortedSetMethodSignatures(t *testing.T) {
	globals.InitGlobals("test")
	ghelpers.MethodSignatures = make(map[string]ghelpers.GMeth)
	Load_Util_SortedSet()

	expected := []string{
		"java/util/SortedSet.<clinit>()V",
		"java/util/SortedSet.add(Ljava/lang/Object;)Z",
		"java/util/SortedSet.addAll(Ljava/util/Collection;)Z",
		"java/util/SortedSet.clear()V",
		"java/util/SortedSet.comparator()Ljava/util/Comparator;",
		"java/util/SortedSet.contains(Ljava/lang/Object;)Z",
		"java/util/SortedSet.containsAll(Ljava/util/Collection;)Z",
		"java/util/SortedSet.first()Ljava/lang/Object;",
		"java/util/SortedSet.getFirst()Ljava/lang/Object;",
		"java/util/SortedSet.getLast()Ljava/lang/Object;",
		"java/util/SortedSet.headSet(Ljava/lang/Object;)Ljava/util/SortedSet;",
		"java/util/SortedSet.isEmpty()Z",
		"java/util/SortedSet.iterator()Ljava/util/Iterator;",
		"java/util/SortedSet.last()Ljava/lang/Object;",
		"java/util/SortedSet.remove(Ljava/lang/Object;)Z",
		"java/util/SortedSet.removeAll(Ljava/util/Collection;)Z",
		"java/util/SortedSet.removeFirst()Ljava/lang/Object;",
		"java/util/SortedSet.removeLast()Ljava/lang/Object;",
		"java/util/SortedSet.retainAll(Ljava/util/Collection;)Z",
		"java/util/SortedSet.reversed()Ljava/util/SortedSet;",
		"java/util/SortedSet.size()I",
		"java/util/SortedSet.subSet(Ljava/lang/Object;Ljava/lang/Object;)Ljava/util/SortedSet;",
		"java/util/SortedSet.tailSet(Ljava/lang/Object;)Ljava/util/SortedSet;",
		"java/util/SortedSet.toArray()[Ljava/lang/Object;",
		"java/util/SortedSet.toArray([Ljava/lang/Object;)[Ljava/lang/Object;",
	}

	for _, sig := range expected {
		if _, ok := ghelpers.MethodSignatures[sig]; !ok {
			t.Fatalf("missing SortedSet signature: %s", sig)
		}
	}
}

func TestSortedSetOperationsViaTreeSet(t *testing.T) {
	globals.InitGlobals("test")
	ghelpers.MethodSignatures = make(map[string]ghelpers.GMeth)
	Load_Util_Tree_Set()
	Load_Util_SortedSet()

	cls := treeSetClassName
	ts := object.MakeEmptyObjectWithClassName(&cls)
	if res := treeSetInit([]any{ts}); res != nil {
		t.Fatalf("treeSetInit failed: %v", res)
	}

	addFn := ghelpers.MethodSignatures["java/util/SortedSet.add(Ljava/lang/Object;)Z"].GFunction
	iterFn := ghelpers.MethodSignatures["java/util/SortedSet.iterator()Ljava/util/Iterator;"].GFunction
	firstFn := ghelpers.MethodSignatures["java/util/SortedSet.first()Ljava/lang/Object;"].GFunction
	lastFn := ghelpers.MethodSignatures["java/util/SortedSet.last()Ljava/lang/Object;"].GFunction
	sizeFn := ghelpers.MethodSignatures["java/util/SortedSet.size()I"].GFunction
	headSetFn := ghelpers.MethodSignatures["java/util/SortedSet.headSet(Ljava/lang/Object;)Ljava/util/SortedSet;"].GFunction
	subSetFn := ghelpers.MethodSignatures["java/util/SortedSet.subSet(Ljava/lang/Object;Ljava/lang/Object;)Ljava/util/SortedSet;"].GFunction

	if result := headSetFn([]any{ts}); result == nil {
		t.Fatal("headSet without an endpoint should return IllegalArgumentException")
	} else if block, ok := result.(*ghelpers.GErrBlk); !ok || block.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("headSet without an endpoint should return IllegalArgumentException, got %T (%v)", result, result)
	}

	for _, s := range []string{"charlie", "alpha", "bravo"} {
		if got := addFn([]any{ts, object.StringObjectFromGoString(s)}).(int64); got != types.JavaBoolTrue {
			t.Fatalf("expected add(%s) to return true", s)
		}
	}

	if sz := sizeFn([]any{ts}).(int64); sz != 3 {
		t.Fatalf("expected size 3, got %d", sz)
	}
	if first := object.GoStringFromStringObject(firstFn([]any{ts}).(*object.Object)); first != "alpha" {
		t.Fatalf("expected first='alpha', got %q", first)
	}
	if last := object.GoStringFromStringObject(lastFn([]any{ts}).(*object.Object)); last != "charlie" {
		t.Fatalf("expected last='charlie', got %q", last)
	}

	head := headSetFn([]any{ts, object.StringObjectFromGoString("bravo")}).(*object.Object)
	if got := sizeFn([]any{head}).(int64); got != 1 || treeSetContains([]any{head, object.StringObjectFromGoString("bravo")}) != types.JavaBoolFalse {
		t.Fatalf("headSet should exclude its endpoint; size=%d", got)
	}
	sub := subSetFn([]any{ts, object.StringObjectFromGoString("alpha"), object.StringObjectFromGoString("charlie")}).(*object.Object)
	if got := sizeFn([]any{sub}).(int64); got != 2 || treeSetContains([]any{sub, object.StringObjectFromGoString("alpha")}) != types.JavaBoolTrue || treeSetContains([]any{sub, object.StringObjectFromGoString("charlie")}) != types.JavaBoolFalse {
		t.Fatalf("subSet should include its lower endpoint and exclude its upper endpoint; size=%d", got)
	}

	it := iterFn([]any{ts}).(*object.Object)
	var got []string
	for {
		hasNext, err := treeSetIteratorHasNext(it)
		if err != nil {
			t.Fatalf("treeSetIteratorHasNext failed: %v", err)
		}
		if !hasNext {
			break
		}
		elem := treeSetIteratorNext(it).(*object.Object)
		got = append(got, object.GoStringFromStringObject(elem))
	}
	want := []string{"alpha", "bravo", "charlie"}
	if len(got) != len(want) {
		t.Fatalf("iterator returned %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("iterator[%d]=%q, want %q", i, got[i], want[i])
		}
	}
}
