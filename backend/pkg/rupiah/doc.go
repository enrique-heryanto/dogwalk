// Package rupiah formats whole-rupiah amounts for people to read.
//
//	rupiah.Format(9000) // "Rp 9.000"
//
// Amounts are int64 whole rupiah everywhere (money is never a float); this
// only renders them, the Indonesian way, with "." between thousands - the
// same form the frontend's formatRupiah shows.
package rupiah
