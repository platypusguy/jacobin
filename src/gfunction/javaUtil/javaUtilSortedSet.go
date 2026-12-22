/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin Authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0)  Consult jacobin.org.
 */

package javaUtil

import (
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/types"
)

// Load_Util_SortedSet registers java.util.SortedSet G-functions.
func Load_Util_SortedSet() {
	ghelpers.MethodSignatures["java/util/SortedSet.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	ghelpers.MethodSignatures["java/util/SortedSet.add(Ljava/lang/Object;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: treeSetAdd}

	ghelpers.MethodSignatures["java/util/SortedSet.addAll(Ljava/util/Collection;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: treeSetAddAll}

	ghelpers.MethodSignatures["java/util/SortedSet.clear()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: treeSetClear}

	ghelpers.MethodSignatures["java/util/SortedSet.comparator()Ljava/util/Comparator;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: treeSetComparator}

	ghelpers.MethodSignatures["java/util/SortedSet.contains(Ljava/lang/Object;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: treeSetContains}

	ghelpers.MethodSignatures["java/util/SortedSet.containsAll(Ljava/util/Collection;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: treeSetContainsAll}

	ghelpers.MethodSignatures["java/util/SortedSet.first()Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: treeSetFirst}

	ghelpers.MethodSignatures["java/util/SortedSet.getFirst()Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: treeSetFirst}

	ghelpers.MethodSignatures["java/util/SortedSet.getLast()Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: treeSetLast}

	ghelpers.MethodSignatures["java/util/SortedSet.headSet(Ljava/lang/Object;)Ljava/util/SortedSet;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: treeSetSortedSetHeadSet}

	ghelpers.MethodSignatures["java/util/SortedSet.isEmpty()Z"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: treeSetIsEmpty}

	ghelpers.MethodSignatures["java/util/SortedSet.iterator()Ljava/util/Iterator;"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: treeSetIterator}

	ghelpers.MethodSignatures["java/util/SortedSet.last()Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: treeSetLast}

	ghelpers.MethodSignatures["java/util/SortedSet.remove(Ljava/lang/Object;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: treeSetRemove}

	ghelpers.MethodSignatures["java/util/SortedSet.removeAll(Ljava/util/Collection;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: treeSetRemoveAll}

	ghelpers.MethodSignatures["java/util/SortedSet.removeFirst()Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: treeSetRemoveFirst}

	ghelpers.MethodSignatures["java/util/SortedSet.removeLast()Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: treeSetRemoveLast}

	ghelpers.MethodSignatures["java/util/SortedSet.retainAll(Ljava/util/Collection;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: treeSetRetainAll}

	ghelpers.MethodSignatures["java/util/SortedSet.reversed()Ljava/util/SortedSet;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: treeSetDescendingSet}

	ghelpers.MethodSignatures["java/util/SortedSet.size()I"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: treeSetSize}

	ghelpers.MethodSignatures["java/util/SortedSet.subSet(Ljava/lang/Object;Ljava/lang/Object;)Ljava/util/SortedSet;"] =
		ghelpers.GMeth{ParamSlots: 2, NeedsContext: true, GFunction: treeSetSortedSetSubSet}

	ghelpers.MethodSignatures["java/util/SortedSet.tailSet(Ljava/lang/Object;)Ljava/util/SortedSet;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: treeSetTailSetInclusive}

	ghelpers.MethodSignatures["java/util/SortedSet.toArray()[Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: treeSetToArray}

	ghelpers.MethodSignatures["java/util/SortedSet.toArray([Ljava/lang/Object;)[Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: treeSetToArray}
}

func treeSetSortedSetHeadSet(params []interface{}) interface{} {
	_, offset := treeSetContext(params)
	if len(params) <= offset+1 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "headSet is missing endpoint")
	}
	return treeSetHeadSet(append(append([]interface{}(nil), params...), int64(types.JavaBoolFalse)))
}

func treeSetSortedSetSubSet(params []interface{}) interface{} {
	_, offset := treeSetContext(params)
	if len(params) <= offset+2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "subSet is missing endpoints")
	}
	return treeSetSubSet(append(append([]interface{}(nil), params[:offset+2]...), int64(types.JavaBoolTrue), params[offset+2], int64(types.JavaBoolFalse)))
}
