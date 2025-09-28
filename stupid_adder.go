package stupidadder1

import "fmt"

type stupidArgument any

func Add(stupidArgument1, stupidArgument2 stupidArgument) (int64, error) {

	switch stupidArgument1.(type) {
	case int64:

		{
			switch stupidArgument2.(type) {
			case int64:
				return stupidArgument1.(int64) + stupidArgument2.(int64), nil
			default:
				return -9999999, fmt.Errorf("use int64 stupid")
			}
		}
	default:
		return -9999999, fmt.Errorf("use int64 stupid")
	}

	return -9999999, fmt.Errorf("some shit happens")

}
