package fsm

type BucketID uint8

const (
	BucketFree0 BucketID = iota
	BucketFree1To128
	BucketFree129To256
	BucketFree257To512
	BucketFree513To1024
	BucketFree1025To2048
	BucketFree2049Plus
	BucketEmpty

	bucketCount
)

type Bucket struct {
	PageIDs []uint32
}

type FSM struct {
	Buckets    []Bucket
	PageBucket map[uint32]BucketID
}

func NewFSM() *FSM {
	return &FSM{
		Buckets:    make([]Bucket, bucketCount),
		PageBucket: make(map[uint32]BucketID),
	}
}

func BucketForPage(freeSpace int, isEmpty bool) BucketID {
	if isEmpty {
		return BucketEmpty
	}

	switch {
	case freeSpace <= 0:
		return BucketFree0
	case freeSpace <= 128:
		return BucketFree1To128
	case freeSpace <= 256:
		return BucketFree129To256
	case freeSpace <= 512:
		return BucketFree257To512
	case freeSpace <= 1024:
		return BucketFree513To1024
	case freeSpace <= 2048:
		return BucketFree1025To2048
	default:
		return BucketFree2049Plus
	}
}

func MinBucketForRequired(required int) (BucketID, bool) {
	if required <= 0 {
		return BucketFree0, false
	}

	switch {
	case required <= 128:
		return BucketFree1To128, true
	case required <= 256:
		return BucketFree129To256, true
	case required <= 512:
		return BucketFree257To512, true
	case required <= 1024:
		return BucketFree513To1024, true
	case required <= 2048:
		return BucketFree1025To2048, true
	default:
		return BucketFree2049Plus, true
	}
}

func (f *FSM) Update(pageID uint32, freeSpace int, isEmpty bool) {
	newBucket := BucketForPage(freeSpace, isEmpty)

	if oldBucket, ok := f.PageBucket[pageID]; ok {
		f.removeFromBucket(oldBucket, pageID)
	}

	f.Buckets[newBucket].PageIDs = append(f.Buckets[newBucket].PageIDs, pageID)
	f.PageBucket[pageID] = newBucket
}

func (f *FSM) Remove(pageID uint32) {
	oldBucket, ok := f.PageBucket[pageID]
	if !ok {
		return
	}

	f.removeFromBucket(oldBucket, pageID)
	delete(f.PageBucket, pageID)
}

func (f *FSM) FindPage(requiredFreeSpace int) (uint32, bool) {
	start, ok := MinBucketForRequired(requiredFreeSpace)
	if !ok {
		return 0, false
	}

	for b := start; b <= BucketFree2049Plus; b++ {
		if pageID, ok := f.firstFromBucket(b); ok {
			return pageID, true
		}
	}

	// Empty pages are assumed to have full page free space.
	if pageID, ok := f.firstFromBucket(BucketEmpty); ok {
		return pageID, true
	}

	return 0, false
}

func (f *FSM) removeFromBucket(bucket BucketID, pageID uint32) {
	pages := f.Buckets[bucket].PageIDs

	for i, id := range pages {
		if id == pageID {
			pages[i] = pages[len(pages)-1]
			f.Buckets[bucket].PageIDs = pages[:len(pages)-1]
			return
		}
	}
}

func (f *FSM) firstFromBucket(bucket BucketID) (uint32, bool) {
	pages := f.Buckets[bucket].PageIDs
	if len(pages) == 0 {
		return 0, false
	}

	return pages[0], true
}
