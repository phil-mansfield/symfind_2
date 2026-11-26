package layout

type OnDiskFormat struct {
	Branch []int64
	Snap   []uint16
	Size   []uint8
}

type InRAMFormat struct {
	ID     []int64
	Branch []int64
	Snap   []uint16
	
	Next *InRAMFormat
}

type BranchByBranchFormat struct {
}
