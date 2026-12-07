package fnv

const (
	fnvp32 uint32 = 0x01000193
	fnvo32 uint32 = 0x811c9dc5
)

// https://en.wikipedia.org/wiki/Fowler%E2%80%93Noll%E2%80%93Vo_hash_function#FNV-1a_hash

// algorithm fnv-1a is
//     hash := FNV_offset_basis

//     for each byte_of_data to be hashed do
//         hash := hash XOR byte_of_data
//         hash := hash × FNV_prime

//     return hash

func FNV1aHash32[T string | []byte](input T) uint32 {
	hash := fnvo32

	// for each byte_of_data to be hashed do
	//   hash := hash XOR byte_of_data
	//   hash := hash × FNV_prime

	for i := range len(input) {
		hash ^= uint32(input[i])
		hash *= fnvp32
	}

	return hash
}

type Hasher32a struct {
	value uint32
}

func (h *Hasher32a) Reset() {
	h.value = fnvo32
}
func (h *Hasher32a) AddByte(b byte) {
	h.value ^= uint32(b)
	h.value *= fnvp32
}
func (h Hasher32a) Sum() uint32 {
	return h.value
}
