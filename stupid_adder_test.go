package stupidadder1_test

import (
	"log"
	stupidadder1 "stupid_adder_1"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStupidAdder(t *testing.T) {
	testname := "Fuck you"

	log.Println(testname)
	fuckingResult, _ := stupidadder1.Add(int64(1), int64(2))
	require.Equal(t, int64(3), fuckingResult)

	fuckingResult, fuckingError1 := stupidadder1.Add((1), (2))
	require.Equal(t, int64(-9999999), fuckingResult)

	require.ErrorContains(t, fuckingError1, "stupid")
}
