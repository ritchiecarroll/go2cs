package main

func bpLow(bp BP) []byte { return (*[8]byte)(bp)[2:5] }

func bpThree(bp BP) []byte { return (*[8]byte)(bp)[1:3:6] }

func namedPtr(pa *A8) []byte { return (*[8]byte)(pa)[1:4] }
