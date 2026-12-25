// Package numeric is exact arithmetic ported from precisekit's math module.
//
// Addition, subtraction, comparison and rounding live on decimal.Decimal. Multiply, Divide
// and Power differ from the methods Mul, Quo and Pow in what they promise:
//
//   - A product, quotient or power too small to hold is errs.ErrUnderflow. Mul can return
//     zero for two non-zero factors.
//   - Divide and Power round half-up to the given number of significant digits. Pow rounds
//     half-up too; Quo takes a rounding mode.
//   - An integer base with a non-negative exponent stays exact in Power, whatever the
//     precision. Pow is exact only for a precision of 0, which Power refuses.
//   - A fractional exponent is errs.ErrNotInteger from Power and errs.ErrInvalidArgValue
//     from Pow.
package numeric
