package vancache

func mbToBytes(mb int) int {
	return mb * 1024 * 1024
}

func isPowerOfTwoInt(n int) bool {
	return (n != 0) && (n&(n-1)) == 0
}
