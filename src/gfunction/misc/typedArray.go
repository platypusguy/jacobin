package misc

import (
	"fmt"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/object"
)

var typedArrayClasses = []string{"[B", "[C", "[D", "[F", "[I", "[J", "[S", "[Z", "[Ljava/lang/Object;"}

func Load_Ref_And_Type_Array() {
	for _, arrayClass := range typedArrayClasses {
		ghelpers.MethodSignatures[arrayClass+".clone()Ljava/lang/Object;"] =
			ghelpers.GMeth{ParamSlots: 0, GFunction: cloneTypedArray}
	}
}

func cloneTypedArray(params []any) any {
	objectRef, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.VirtualMachineError,
			fmt.Sprintf("cloneTypedArray: objectRef has type %T, expected *object.Object", params[0]))
	}
	if object.IsNull(objectRef) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "cloneTypedArray: objectRef is null")
	}

	clonedArray, err := object.CloneArray(objectRef)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.InternalException, "cloneTypedArray: "+err.Error())
	}
	return clonedArray
}
