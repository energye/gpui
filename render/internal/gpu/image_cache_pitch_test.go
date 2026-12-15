//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

//go:build !nogpu

package gpu

import "testing"

func TestPadImageRowsPitch256(t *testing.T) {
	rowBytes := 3 * 4
	rows := 2
	data := make([]byte, rowBytes*rows)
	for i := range data {
		data[i] = byte(i + 1)
	}
	pitch := alignTextureBytesPerRow(uint32(rowBytes))
	if pitch != 256 {
		t.Fatalf("pitch = %d want 256", pitch)
	}
	out, owner := padImageRows(data, rowBytes, rows, pitch)
	defer releaseImageStaging(owner)
	if len(out) != int(pitch)*rows {
		t.Fatalf("padded len = %d want %d", len(out), int(pitch)*rows)
	}
	for row := 0; row < rows; row++ {
		for i := 0; i < rowBytes; i++ {
			if out[row*int(pitch)+i] != data[row*rowBytes+i] {
				t.Fatalf("row %d byte %d mismatch", row, i)
			}
		}
		for i := rowBytes; i < int(pitch); i++ {
			if out[row*int(pitch)+i] != 0 {
				t.Fatalf("row %d pad %d not zero", row, i)
			}
		}
	}
}
