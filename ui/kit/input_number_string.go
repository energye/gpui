//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

// input_number_string.go — InputNumber stringMode 高精度十进制（official
// stringMode）：值以精确十进制字符串承载，步进/钳制/精度全部走 big.Rat，
// 避免 float64 往返丢精度（大数 / 多位小数）。

import (
	"math/big"
	"strconv"
	"strings"
)

// inNumStr renders a float64 prop (step/min/max) as a decimal string.
func inNumStr(f float64) string { return strconv.FormatFloat(f, 'g', -1, 64) }

// inParseRat parses a decimal string into an exact rational.
func inParseRat(s string) (*big.Rat, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, false
	}
	r, ok := new(big.Rat).SetString(s)
	return r, ok
}

// inRatFmt formats a rational as a decimal string; precision < 0 keeps the
// minimal exact representation, otherwise rounds half-away-from-zero to that
// many decimals (official precision).
func inRatFmt(r *big.Rat, precision int) string {
	if r == nil {
		return ""
	}
	if precision >= 0 {
		scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(precision)), nil)
		num := new(big.Int).Mul(r.Num(), scale)
		q, rem := new(big.Int).QuoRem(num, r.Denom(), new(big.Int))
		absRem := new(big.Int).Abs(rem)
		absRem.Lsh(absRem, 1) // 2*|rem|
		if absRem.Cmp(r.Denom()) >= 0 {
			if num.Sign() < 0 {
				q.Sub(q, big.NewInt(1))
			} else {
				q.Add(q, big.NewInt(1))
			}
		}
		f := new(big.Float).SetInt(q)
		f.Quo(f, new(big.Float).SetInt(scale))
		return f.Text('f', precision)
	}
	f := new(big.Float).SetRat(r)
	return f.Text('f', -1)
}

// inNumClampRound clamps a decimal string into [min,max] then applies precision.
func inNumClampRound(p InputNumberProps, s string) string {
	r, ok := inParseRat(s)
	if !ok {
		return s
	}
	if p.MinSet {
		if mn, ok := inParseRat(inNumStr(p.Min)); ok && r.Cmp(mn) < 0 {
			r = mn
		}
	}
	if p.MaxSet {
		if mx, ok := inParseRat(inNumStr(p.Max)); ok && r.Cmp(mx) > 0 {
			r = mx
		}
	}
	prec := -1
	if p.PrecisionSet && p.Precision >= 0 {
		prec = p.Precision
	}
	return inRatFmt(r, prec)
}

// inNumStepStr adds delta (a float64 prop) to a decimal string exactly, then
// clamps + rounds.
func inNumStepStr(p InputNumberProps, s string, delta float64) string {
	r, ok := inParseRat(s)
	if !ok {
		r = new(big.Rat)
	}
	d, ok := inParseRat(inNumStr(delta))
	if !ok {
		d = new(big.Rat)
	}
	r.Add(r, d)
	return inNumClampRound(p, inRatFmt(r, -1))
}

// FormatInputNumberStr shows a stringMode value (applies precision for display
// without clamping; clamp happens on commit).
func FormatInputNumberStr(p InputNumberProps, s string) string {
	if r, ok := inParseRat(s); ok {
		prec := -1
		if p.PrecisionSet && p.Precision >= 0 {
			prec = p.Precision
		}
		return inRatFmt(r, prec)
	}
	return s
}
