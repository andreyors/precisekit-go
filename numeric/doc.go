// Package numeric is exact arithmetic ported from precisekit's math module.
//
// Addition, subtraction, comparison and rounding live on decimal.Decimal. Multiply, Divide
// and Power differ from the methods Mul, Quo and Pow in what they promise:
//
//   - A product, quotient or power too small to hold is errs.ErrUnderflow. Mul can return
//     zero for two non-zero factors.
//   - Divide and Power round half-up to the given number of significant digits. Use Quo or
//     Pow to choose another rounding mode.
//   - Power takes its exponent as a Decimal and refuses one that is not an integer. Pow
//     takes a Go integer.
package numeric
