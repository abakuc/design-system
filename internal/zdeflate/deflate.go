// Package zdeflate is a Go translation of the parts of zlib 1.3.1 that CPython's
// zlib module runs for zlib.compressobj(level, DEFLATED, -15) with the default
// memLevel 8 and strategy Z_DEFAULT_STRATEGY at levels 4 to 9: deflate_slow,
// longest_match, fill_window and the Huffman coding of trees.c. It exists so the
// design-system archives are byte-identical to the ones Python's zipfile and gzip
// modules write; Go's compress/flate produces different (valid) streams.
//
// The output is the raw deflate stream of a single deflate(Z_FINISH) over the whole
// input, which zlib makes identical to compress() calls of any chunking followed by
// flush(Z_FINISH).
//
// Translated from zlib 1.3.1 deflate.c and trees.c:
//
//	Copyright (C) 1995-2024 Jean-loup Gailly and Mark Adler
//
//	This software is provided 'as-is', without any express or implied
//	warranty.  In no event will the authors be held liable for any damages
//	arising from the use of this software.
//
//	Permission is granted to anyone to use this software for any purpose,
//	including commercial applications, and to alter it and redistribute it
//	freely, subject to the following restrictions:
//
//	1. The origin of this software must not be misrepresented; you must not
//	   claim that you wrote the original software. If you use this software
//	   in a product, an acknowledgment in the product documentation would be
//	   appreciated but is not required.
//	2. Altered source versions must be plainly marked as such, and must not be
//	   misrepresented as being the original software.
//	3. This notice may not be removed or altered from any source distribution.
//
// This is an altered version: a Go translation restricted to the code paths above.
package zdeflate

import "fmt"

const (
	minMatch     = 3
	maxMatch     = 258
	minLookahead = maxMatch + minMatch + 1
	wBits        = 15
	wSize        = 1 << wBits
	wMask        = wSize - 1
	maxDist      = wSize - minLookahead
	memLevel     = 8
	hashBits     = memLevel + 7
	hashSize     = 1 << hashBits
	hashMask     = hashSize - 1
	hashShift    = (hashBits + minMatch - 1) / minMatch
	litBufsize   = 1 << (memLevel + 6)
	symEnd       = (litBufsize - 1) * 3
	windowSize   = 2 * wSize
	winInit      = maxMatch
	tooFar       = 4096
	nilPos       = 0

	lengthCodes = 29
	literals    = 256
	lCodes      = literals + 1 + lengthCodes
	dCodes      = 30
	blCodes     = 19
	heapSize    = 2*lCodes + 1
	maxBits     = 15
	maxBLBits   = 7
	endBlock    = 256
	rep3to6     = 16
	repz3to10   = 17
	repz11to138 = 18
	bufSize     = 16

	storedBlock = 0
	staticTrees = 1
	dynTrees    = 2
)

type config struct{ good, lazy, nice, chain int }

var configurationTable = [10]config{
	4: {4, 4, 16, 16},
	5: {8, 16, 32, 32},
	6: {8, 16, 128, 128},
	7: {8, 32, 128, 256},
	8: {32, 128, 258, 1024},
	9: {32, 258, 258, 4096},
}

// ctData mirrors zlib's ct_data: fc holds freq or code, dl holds dad or len.
type ctData struct{ fc, dl uint16 }

type staticTreeDesc struct {
	staticTree []ctData
	extraBits  []int
	extraBase  int
	elems      int
	maxLength  int
}

type treeDesc struct {
	dynTree  []ctData
	maxCode  int
	statDesc *staticTreeDesc
}

var (
	extraLbits  = []int{0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 1, 1, 2, 2, 2, 2, 3, 3, 3, 3, 4, 4, 4, 4, 5, 5, 5, 5, 0}
	extraDbits  = []int{0, 0, 0, 0, 1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7, 7, 8, 8, 9, 9, 10, 10, 11, 11, 12, 12, 13, 13}
	extraBlbits = []int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 2, 3, 7}
	blOrder     = []int{16, 17, 18, 0, 8, 7, 9, 6, 10, 5, 11, 4, 12, 3, 13, 2, 14, 1, 15}

	staticLtree [lCodes + 2]ctData
	staticDtree [dCodes]ctData
	distCode    [512]uint8
	lengthCode  [maxMatch - minMatch + 1]uint8
	baseLength  [lengthCodes]int
	baseDist    [dCodes]int

	staticLDesc, staticDDesc, staticBLDesc staticTreeDesc
)

func init() {
	length := 0
	code := 0
	for code = 0; code < lengthCodes-1; code++ {
		baseLength[code] = length
		for n := 0; n < 1<<extraLbits[code]; n++ {
			lengthCode[length] = uint8(code)
			length++
		}
	}
	lengthCode[length-1] = uint8(code)
	dist := 0
	for code = 0; code < 16; code++ {
		baseDist[code] = dist
		for n := 0; n < 1<<extraDbits[code]; n++ {
			distCode[dist] = uint8(code)
			dist++
		}
	}
	dist >>= 7
	for ; code < dCodes; code++ {
		baseDist[code] = dist << 7
		for n := 0; n < 1<<(extraDbits[code]-7); n++ {
			distCode[256+dist] = uint8(code)
			dist++
		}
	}
	var blCount [maxBits + 1]uint16
	n := 0
	for n <= 143 {
		staticLtree[n].dl = 8
		n++
		blCount[8]++
	}
	for n <= 255 {
		staticLtree[n].dl = 9
		n++
		blCount[9]++
	}
	for n <= 279 {
		staticLtree[n].dl = 7
		n++
		blCount[7]++
	}
	for n <= 287 {
		staticLtree[n].dl = 8
		n++
		blCount[8]++
	}
	genCodes(staticLtree[:], lCodes+1, blCount[:])
	for n := 0; n < dCodes; n++ {
		staticDtree[n].dl = 5
		staticDtree[n].fc = uint16(biReverse(uint(n), 5))
	}
	staticLDesc = staticTreeDesc{staticLtree[:], extraLbits, literals + 1, lCodes, maxBits}
	staticDDesc = staticTreeDesc{staticDtree[:], extraDbits, 0, dCodes, maxBits}
	staticBLDesc = staticTreeDesc{nil, extraBlbits, 0, blCodes, maxBLBits}
}

func dCode(dist uint) uint8 {
	if dist < 256 {
		return distCode[dist]
	}
	return distCode[256+(dist>>7)]
}

type state struct {
	input []byte // unread input (next_in/avail_in)

	window []byte
	prev   []uint16
	head   []uint16

	insH           uint
	highWater      int
	strstart       int
	blockStart     int
	lookahead      int
	insert         int
	matchLength    int
	prevLength     int
	matchAvailable bool
	matchStart     int
	prevMatch      int

	maxLazyMatch, goodMatch, niceMatch, maxChainLength int

	dynLtree [heapSize]ctData
	dynDtree [2*dCodes + 1]ctData
	blTree   [2*blCodes + 1]ctData
	lDesc    treeDesc
	dDesc    treeDesc
	blDesc   treeDesc
	blCount  [maxBits + 1]uint16
	heap     [2*lCodes + 1]int
	heapLen  int
	heapMax  int
	depth    [2*lCodes + 1]uint8

	symBuf  []byte
	symNext int
	optLen  uint64
	statLen uint64
	matches int

	out    []byte
	biBuf  uint16
	biVal  int
	finish bool
}

// Deflate returns the raw deflate stream (no zlib or gzip wrapper) zlib 1.3.1
// writes for data at the given level, which must be 4 to 9.
func Deflate(data []byte, level int) []byte {
	if level < 4 || level > 9 {
		panic(fmt.Sprintf("zdeflate: level %d is not implemented", level))
	}
	c := configurationTable[level]
	s := &state{
		input:          data,
		window:         make([]byte, windowSize),
		prev:           make([]uint16, wSize),
		head:           make([]uint16, hashSize),
		symBuf:         make([]byte, symEnd+3),
		maxLazyMatch:   c.lazy,
		goodMatch:      c.good,
		niceMatch:      c.nice,
		maxChainLength: c.chain,
		matchLength:    minMatch - 1,
		prevLength:     minMatch - 1,
	}
	s.lDesc = treeDesc{dynTree: s.dynLtree[:], statDesc: &staticLDesc}
	s.dDesc = treeDesc{dynTree: s.dynDtree[:], statDesc: &staticDDesc}
	s.blDesc = treeDesc{dynTree: s.blTree[:], statDesc: &staticBLDesc}
	s.initBlock()
	s.deflateSlow()
	return s.out
}

func (s *state) updateHash(c byte) { s.insH = ((s.insH << hashShift) ^ uint(c)) & hashMask }

func (s *state) insertString(str int) int {
	s.updateHash(s.window[str+minMatch-1])
	h := s.head[s.insH]
	s.prev[str&wMask] = h
	s.head[s.insH] = uint16(str)
	return int(h)
}

func (s *state) slideHash() {
	for i := range s.head {
		m := int(s.head[i])
		if m >= wSize {
			s.head[i] = uint16(m - wSize)
		} else {
			s.head[i] = nilPos
		}
	}
	for i := range s.prev {
		m := int(s.prev[i])
		if m >= wSize {
			s.prev[i] = uint16(m - wSize)
		} else {
			s.prev[i] = nilPos
		}
	}
}

func (s *state) readBuf(dst []byte) int {
	n := copy(dst, s.input)
	s.input = s.input[n:]
	return n
}

func (s *state) fillWindow() {
	for {
		more := windowSize - s.lookahead - s.strstart
		if s.strstart >= wSize+maxDist {
			copy(s.window[:wSize-more], s.window[wSize:wSize+wSize-more])
			s.matchStart -= wSize
			s.strstart -= wSize
			s.blockStart -= wSize
			if s.insert > s.strstart {
				s.insert = s.strstart
			}
			s.slideHash()
			more += wSize
		}
		if len(s.input) == 0 {
			break
		}
		n := s.readBuf(s.window[s.strstart+s.lookahead : s.strstart+s.lookahead+more])
		s.lookahead += n
		if s.lookahead+s.insert >= minMatch {
			str := s.strstart - s.insert
			s.insH = uint(s.window[str])
			s.updateHash(s.window[str+1])
			for s.insert != 0 {
				s.updateHash(s.window[str+minMatch-1])
				s.prev[str&wMask] = s.head[s.insH]
				s.head[s.insH] = uint16(str)
				str++
				s.insert--
				if s.lookahead+s.insert < minMatch {
					break
				}
			}
		}
		if !(s.lookahead < minLookahead && len(s.input) != 0) {
			break
		}
	}
	if s.highWater < windowSize {
		curr := s.strstart + s.lookahead
		if s.highWater < curr {
			init := windowSize - curr
			if init > winInit {
				init = winInit
			}
			clear(s.window[curr : curr+init])
			s.highWater = curr + init
		} else if s.highWater < curr+winInit {
			init := curr + winInit - s.highWater
			if init > windowSize-s.highWater {
				init = windowSize - s.highWater
			}
			clear(s.window[s.highWater : s.highWater+init])
			s.highWater += init
		}
	}
}

func (s *state) longestMatch(curMatch int) int {
	chainLength := s.maxChainLength
	scan := s.strstart
	bestLen := s.prevLength
	niceMatch := s.niceMatch
	limit := nilPos
	if s.strstart > maxDist {
		limit = s.strstart - maxDist
	}
	w := s.window
	strend := s.strstart + maxMatch
	scanEnd1 := w[scan+bestLen-1]
	scanEnd := w[scan+bestLen]
	if s.prevLength >= s.goodMatch {
		chainLength >>= 2
	}
	if niceMatch > s.lookahead {
		niceMatch = s.lookahead
	}
	for {
		match := curMatch
		if w[match+bestLen] != scanEnd || w[match+bestLen-1] != scanEnd1 ||
			w[match] != w[scan] || w[match+1] != w[scan+1] {
			goto next
		}
		{
			sp := scan + 2
			mp := match + 2
			// zlib compares in unrolled groups of eight and checks scan < strend
			// only after each group; the 256th comparison is at strstart+258.
			for {
				matched := true
				for i := 0; i < 8; i++ {
					sp++
					mp++
					if w[sp] != w[mp] {
						matched = false
						break
					}
				}
				if !matched || sp >= strend {
					break
				}
			}
			length := maxMatch - (strend - sp)
			if length > bestLen {
				s.matchStart = curMatch
				bestLen = length
				if length >= niceMatch {
					break
				}
				scanEnd1 = w[scan+bestLen-1]
				scanEnd = w[scan+bestLen]
			}
		}
	next:
		curMatch = int(s.prev[curMatch&wMask])
		if curMatch <= limit {
			break
		}
		chainLength--
		if chainLength == 0 {
			break
		}
	}
	if bestLen <= s.lookahead {
		return bestLen
	}
	return s.lookahead
}

func (s *state) flushBlock(last bool) {
	var buf []byte
	if s.blockStart >= 0 {
		buf = s.window[s.blockStart:]
	}
	s.trFlushBlock(buf, s.strstart-s.blockStart, last)
	s.blockStart = s.strstart
}

func (s *state) tallyLit(c byte) bool {
	s.symBuf[s.symNext] = 0
	s.symBuf[s.symNext+1] = 0
	s.symBuf[s.symNext+2] = c
	s.symNext += 3
	s.dynLtree[c].fc++
	return s.symNext == symEnd
}

func (s *state) tallyDist(distance, length int) bool {
	s.symBuf[s.symNext] = byte(distance)
	s.symBuf[s.symNext+1] = byte(distance >> 8)
	s.symBuf[s.symNext+2] = byte(length)
	s.symNext += 3
	dist := uint(uint16(distance)) - 1
	s.dynLtree[int(lengthCode[uint8(length)])+literals+1].fc++
	s.dynDtree[dCode(dist)].fc++
	return s.symNext == symEnd
}

func (s *state) deflateSlow() {
	for {
		if s.lookahead < minLookahead {
			s.fillWindow()
			if s.lookahead == 0 {
				break
			}
		}
		hashHead := nilPos
		if s.lookahead >= minMatch {
			hashHead = s.insertString(s.strstart)
		}
		s.prevLength, s.prevMatch = s.matchLength, s.matchStart
		s.matchLength = minMatch - 1
		if hashHead != nilPos && s.prevLength < s.maxLazyMatch && s.strstart-hashHead <= maxDist {
			s.matchLength = s.longestMatch(hashHead)
			if s.matchLength <= 5 && s.matchLength == minMatch && s.strstart-s.matchStart > tooFar {
				s.matchLength = minMatch - 1
			}
		}
		if s.prevLength >= minMatch && s.matchLength <= s.prevLength {
			maxInsert := s.strstart + s.lookahead - minMatch
			bflush := s.tallyDist(s.strstart-1-s.prevMatch, s.prevLength-minMatch)
			s.lookahead -= s.prevLength - 1
			s.prevLength -= 2
			for {
				s.strstart++
				if s.strstart <= maxInsert {
					s.insertString(s.strstart)
				}
				s.prevLength--
				if s.prevLength == 0 {
					break
				}
			}
			s.matchAvailable = false
			s.matchLength = minMatch - 1
			s.strstart++
			if bflush {
				s.flushBlock(false)
			}
		} else if s.matchAvailable {
			if s.tallyLit(s.window[s.strstart-1]) {
				s.flushBlock(false)
			}
			s.strstart++
			s.lookahead--
		} else {
			s.matchAvailable = true
			s.strstart++
			s.lookahead--
		}
	}
	if s.matchAvailable {
		s.tallyLit(s.window[s.strstart-1])
		s.matchAvailable = false
	}
	if s.strstart < minMatch-1 {
		s.insert = s.strstart
	} else {
		s.insert = minMatch - 1
	}
	s.flushBlock(true)
}

// trees.c

func (s *state) putByte(c byte) { s.out = append(s.out, c) }

func (s *state) putShort(w uint16) { s.out = append(s.out, byte(w), byte(w>>8)) }

func biReverse(code uint, length int) uint {
	var res uint
	for {
		res |= code & 1
		code >>= 1
		res <<= 1
		length--
		if length <= 0 {
			break
		}
	}
	return res >> 1
}

func (s *state) biWindup() {
	if s.biVal > 8 {
		s.putShort(s.biBuf)
	} else if s.biVal > 0 {
		s.putByte(byte(s.biBuf))
	}
	s.biBuf = 0
	s.biVal = 0
}

func genCodes(tree []ctData, maxCode int, blCount []uint16) {
	var nextCode [maxBits + 1]uint16
	var code uint
	for bits := 1; bits <= maxBits; bits++ {
		code = (code + uint(blCount[bits-1])) << 1
		nextCode[bits] = uint16(code)
	}
	for n := 0; n <= maxCode; n++ {
		length := int(tree[n].dl)
		if length == 0 {
			continue
		}
		tree[n].fc = uint16(biReverse(uint(nextCode[length]), length))
		nextCode[length]++
	}
}

func (s *state) sendBits(value, length int) {
	if s.biVal > bufSize-length {
		s.biBuf |= uint16(value) << s.biVal
		s.putShort(s.biBuf)
		s.biBuf = uint16(value) >> (bufSize - s.biVal)
		s.biVal += length - bufSize
	} else {
		s.biBuf |= uint16(value) << s.biVal
		s.biVal += length
	}
}

func (s *state) sendCode(c int, tree []ctData) { s.sendBits(int(tree[c].fc), int(tree[c].dl)) }

func (s *state) initBlock() {
	for n := 0; n < lCodes; n++ {
		s.dynLtree[n].fc = 0
	}
	for n := 0; n < dCodes; n++ {
		s.dynDtree[n].fc = 0
	}
	for n := 0; n < blCodes; n++ {
		s.blTree[n].fc = 0
	}
	s.dynLtree[endBlock].fc = 1
	s.optLen, s.statLen = 0, 0
	s.symNext, s.matches = 0, 0
}

func smaller(tree []ctData, n, m int, depth []uint8) bool {
	return tree[n].fc < tree[m].fc || (tree[n].fc == tree[m].fc && depth[n] <= depth[m])
}

func (s *state) pqdownheap(tree []ctData, k int) {
	v := s.heap[k]
	j := k << 1
	for j <= s.heapLen {
		if j < s.heapLen && smaller(tree, s.heap[j+1], s.heap[j], s.depth[:]) {
			j++
		}
		if smaller(tree, v, s.heap[j], s.depth[:]) {
			break
		}
		s.heap[k] = s.heap[j]
		k = j
		j <<= 1
	}
	s.heap[k] = v
}

func (s *state) genBitlen(desc *treeDesc) {
	tree := desc.dynTree
	maxCode := desc.maxCode
	stree := desc.statDesc.staticTree
	extra := desc.statDesc.extraBits
	base := desc.statDesc.extraBase
	maxLength := desc.statDesc.maxLength
	overflow := 0
	for bits := 0; bits <= maxBits; bits++ {
		s.blCount[bits] = 0
	}
	tree[s.heap[s.heapMax]].dl = 0
	h := s.heapMax + 1
	for ; h < heapSize; h++ {
		n := s.heap[h]
		bits := int(tree[tree[n].dl].dl) + 1
		if bits > maxLength {
			bits = maxLength
			overflow++
		}
		tree[n].dl = uint16(bits)
		if n > maxCode {
			continue
		}
		s.blCount[bits]++
		xbits := 0
		if n >= base {
			xbits = extra[n-base]
		}
		f := uint64(tree[n].fc)
		s.optLen += f * uint64(bits+xbits)
		if stree != nil {
			s.statLen += f * uint64(int(stree[n].dl)+xbits)
		}
	}
	if overflow == 0 {
		return
	}
	for {
		bits := maxLength - 1
		for s.blCount[bits] == 0 {
			bits--
		}
		s.blCount[bits]--
		s.blCount[bits+1] += 2
		s.blCount[maxLength]--
		overflow -= 2
		if overflow <= 0 {
			break
		}
	}
	for bits := maxLength; bits != 0; bits-- {
		n := int(s.blCount[bits])
		for n != 0 {
			h--
			m := s.heap[h]
			if m > maxCode {
				continue
			}
			if int(tree[m].dl) != bits {
				s.optLen += uint64(int64(bits)-int64(tree[m].dl)) * uint64(tree[m].fc)
				tree[m].dl = uint16(bits)
			}
			n--
		}
	}
}

func (s *state) buildTree(desc *treeDesc) {
	tree := desc.dynTree
	stree := desc.statDesc.staticTree
	elems := desc.statDesc.elems
	maxCode := -1
	s.heapLen, s.heapMax = 0, heapSize
	for n := 0; n < elems; n++ {
		if tree[n].fc != 0 {
			s.heapLen++
			s.heap[s.heapLen] = n
			maxCode = n
			s.depth[n] = 0
		} else {
			tree[n].dl = 0
		}
	}
	for s.heapLen < 2 {
		node := 0
		if maxCode < 2 {
			maxCode++
			node = maxCode
		}
		s.heapLen++
		s.heap[s.heapLen] = node
		tree[node].fc = 1
		s.depth[node] = 0
		s.optLen--
		if stree != nil {
			s.statLen -= uint64(stree[node].dl)
		}
	}
	desc.maxCode = maxCode
	for n := s.heapLen / 2; n >= 1; n-- {
		s.pqdownheap(tree, n)
	}
	node := elems
	for {
		n := s.heap[1]
		s.heap[1] = s.heap[s.heapLen]
		s.heapLen--
		s.pqdownheap(tree, 1)
		m := s.heap[1]
		s.heapMax--
		s.heap[s.heapMax] = n
		s.heapMax--
		s.heap[s.heapMax] = m
		tree[node].fc = tree[n].fc + tree[m].fc
		dn, dm := s.depth[n], s.depth[m]
		if dn >= dm {
			s.depth[node] = dn + 1
		} else {
			s.depth[node] = dm + 1
		}
		tree[n].dl = uint16(node)
		tree[m].dl = uint16(node)
		s.heap[1] = node
		node++
		s.pqdownheap(tree, 1)
		if s.heapLen < 2 {
			break
		}
	}
	s.heapMax--
	s.heap[s.heapMax] = s.heap[1]
	s.genBitlen(desc)
	genCodes(tree, maxCode, s.blCount[:])
}

func (s *state) scanTree(tree []ctData, maxCode int) {
	prevlen := -1
	nextlen := int(tree[0].dl)
	count := 0
	maxCount, minCount := 7, 4
	if nextlen == 0 {
		maxCount, minCount = 138, 3
	}
	tree[maxCode+1].dl = 0xffff
	for n := 0; n <= maxCode; n++ {
		curlen := nextlen
		nextlen = int(tree[n+1].dl)
		count++
		if count < maxCount && curlen == nextlen {
			continue
		} else if count < minCount {
			s.blTree[curlen].fc += uint16(count)
		} else if curlen != 0 {
			if curlen != prevlen {
				s.blTree[curlen].fc++
			}
			s.blTree[rep3to6].fc++
		} else if count <= 10 {
			s.blTree[repz3to10].fc++
		} else {
			s.blTree[repz11to138].fc++
		}
		count = 0
		prevlen = curlen
		if nextlen == 0 {
			maxCount, minCount = 138, 3
		} else if curlen == nextlen {
			maxCount, minCount = 6, 3
		} else {
			maxCount, minCount = 7, 4
		}
	}
}

func (s *state) sendTree(tree []ctData, maxCode int) {
	prevlen := -1
	nextlen := int(tree[0].dl)
	count := 0
	maxCount, minCount := 7, 4
	if nextlen == 0 {
		maxCount, minCount = 138, 3
	}
	for n := 0; n <= maxCode; n++ {
		curlen := nextlen
		nextlen = int(tree[n+1].dl)
		count++
		if count < maxCount && curlen == nextlen {
			continue
		} else if count < minCount {
			for {
				s.sendCode(curlen, s.blTree[:])
				count--
				if count == 0 {
					break
				}
			}
		} else if curlen != 0 {
			if curlen != prevlen {
				s.sendCode(curlen, s.blTree[:])
				count--
			}
			s.sendCode(rep3to6, s.blTree[:])
			s.sendBits(count-3, 2)
		} else if count <= 10 {
			s.sendCode(repz3to10, s.blTree[:])
			s.sendBits(count-3, 3)
		} else {
			s.sendCode(repz11to138, s.blTree[:])
			s.sendBits(count-11, 7)
		}
		count = 0
		prevlen = curlen
		if nextlen == 0 {
			maxCount, minCount = 138, 3
		} else if curlen == nextlen {
			maxCount, minCount = 6, 3
		} else {
			maxCount, minCount = 7, 4
		}
	}
}

func (s *state) buildBLTree() int {
	s.scanTree(s.dynLtree[:], s.lDesc.maxCode)
	s.scanTree(s.dynDtree[:], s.dDesc.maxCode)
	s.buildTree(&s.blDesc)
	maxBlindex := blCodes - 1
	for ; maxBlindex >= 3; maxBlindex-- {
		if s.blTree[blOrder[maxBlindex]].dl != 0 {
			break
		}
	}
	s.optLen += 3*(uint64(maxBlindex)+1) + 5 + 5 + 4
	return maxBlindex
}

func (s *state) sendAllTrees(lcodes, dcodes, blcodes int) {
	s.sendBits(lcodes-257, 5)
	s.sendBits(dcodes-1, 5)
	s.sendBits(blcodes-4, 4)
	for rank := 0; rank < blcodes; rank++ {
		s.sendBits(int(s.blTree[blOrder[rank]].dl), 3)
	}
	s.sendTree(s.dynLtree[:], lcodes-1)
	s.sendTree(s.dynDtree[:], dcodes-1)
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

func (s *state) trStoredBlock(buf []byte, storedLen int, last bool) {
	s.sendBits((storedBlock<<1)+b2i(last), 3)
	s.biWindup()
	s.putShort(uint16(storedLen))
	s.putShort(^uint16(storedLen))
	s.out = append(s.out, buf[:storedLen]...)
}

func (s *state) compressBlock(ltree, dtree []ctData) {
	sx := 0
	if s.symNext != 0 {
		for {
			dist := uint(s.symBuf[sx]) | uint(s.symBuf[sx+1])<<8
			lc := int(s.symBuf[sx+2])
			sx += 3
			if dist == 0 {
				s.sendCode(lc, ltree)
			} else {
				code := int(lengthCode[lc])
				s.sendCode(code+literals+1, ltree)
				extra := extraLbits[code]
				if extra != 0 {
					lc -= baseLength[code]
					s.sendBits(lc, extra)
				}
				dist--
				dc := int(dCode(dist))
				s.sendCode(dc, dtree)
				extra = extraDbits[dc]
				if extra != 0 {
					dist -= uint(baseDist[dc])
					s.sendBits(int(dist), extra)
				}
			}
			if sx >= s.symNext {
				break
			}
		}
	}
	s.sendCode(endBlock, ltree)
}

func (s *state) trFlushBlock(buf []byte, storedLen int, last bool) {
	s.buildTree(&s.lDesc)
	s.buildTree(&s.dDesc)
	maxBlindex := s.buildBLTree()
	optLenb := (s.optLen + 3 + 7) >> 3
	staticLenb := (s.statLen + 3 + 7) >> 3
	if staticLenb <= optLenb {
		optLenb = staticLenb
	}
	if uint64(storedLen)+4 <= optLenb && buf != nil {
		s.trStoredBlock(buf, storedLen, last)
	} else if staticLenb == optLenb {
		s.sendBits((staticTrees<<1)+b2i(last), 3)
		s.compressBlock(staticLtree[:], staticDtree[:])
	} else {
		s.sendBits((dynTrees<<1)+b2i(last), 3)
		s.sendAllTrees(s.lDesc.maxCode+1, s.dDesc.maxCode+1, maxBlindex+1)
		s.compressBlock(s.dynLtree[:], s.dynDtree[:])
	}
	s.initBlock()
	if last {
		s.biWindup()
	}
}
