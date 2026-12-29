package plana_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"sync/atomic"
	"time"

	"github.com/arisu-archive/plana-flatbuffers/go/flatdata"
	"github.com/arisu-archive/plana-protos/protos"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/arisu-archive/go-plana/v2/plana"
)

type capturedPacket struct {
	mxBytes   []byte
	jsonBytes []byte
}

func (p capturedPacket) jsonMap() map[string]any {
	var m map[string]any
	Expect(json.Unmarshal(p.jsonBytes, &m)).To(Succeed())
	return m
}

func (p capturedPacket) decodeInto(dst any) {
	Expect(json.Unmarshal(p.jsonBytes, dst)).To(Succeed())
}

type searchTestHarness struct {
	client   *plana.Client
	mu       sync.Mutex
	captured []capturedPacket
	failNext atomic.Bool
}

func newSearchTestHarness() *searchTestHarness {
	h := &searchTestHarness{}
	var xorKey byte

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mxBytes, err := readMultipartMX(r)
		Expect(err).NotTo(HaveOccurred())

		jsonBytes, err := decodePlainMXJSON(mxBytes, xorKey)
		Expect(err).NotTo(HaveOccurred())

		h.mu.Lock()
		h.captured = append(h.captured, capturedPacket{
			mxBytes:   mxBytes,
			jsonBytes: jsonBytes,
		})
		h.mu.Unlock()

		if h.failNext.CompareAndSwap(true, false) {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte("not-json"))
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"Protocol":"OK","Packet":"{}"}`))
	}))
	DeferCleanup(ts.Close)

	baseURL, err := url.Parse(ts.URL)
	Expect(err).NotTo(HaveOccurred())

	client := plana.NewClient(nil, ts.Client())
	client.GameURL = baseURL
	xorKey = client.XorEncryptionKey
	h.client = client

	return h
}

func (h *searchTestHarness) packets() []capturedPacket {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]capturedPacket, len(h.captured))
	copy(out, h.captured)
	return out
}

func (h *searchTestHarness) reset() {
	h.mu.Lock()
	h.captured = nil
	h.mu.Unlock()
}

func readMultipartMX(r *http.Request) ([]byte, error) {
	mediaType, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil {
		return nil, err
	}
	Expect(mediaType).To(Equal("multipart/form-data"))

	mr := multipart.NewReader(r.Body, params["boundary"])
	for {
		part, err := mr.NextPart()
		if err != nil {
			return nil, err
		}
		if part.FormName() == "mx" {
			data, readErr := io.ReadAll(part)
			_ = part.Close()
			return data, readErr
		}
		_ = part.Close()
	}
}

func decodePlainMXJSON(packet []byte, xorKey byte) ([]byte, error) {
	// Header layout: 4B checksum + 4B encoded protocol + 1B keyLen + 1B ivLen + key + iv.
	Expect(len(packet)).To(BeNumerically(">=", 10))
	keyLen := int(packet[8])
	ivLen := int(packet[9])
	payloadOffset := 10 + keyLen + ivLen
	Expect(len(packet)).To(BeNumerically(">", payloadOffset+4))

	xored := packet[payloadOffset:]
	raw := make([]byte, len(xored))
	for i := range xored {
		raw[i] = xored[i] ^ xorKey
	}

	gz, err := gzip.NewReader(bytes.NewReader(raw[4:]))
	if err != nil {
		return nil, err
	}
	defer func() { _ = gz.Close() }()

	return io.ReadAll(gz)
}

func newSearchTestSession(accountID, reqCount int64) *plana.UserSession {
	return &plana.UserSession{
		SessionKey: &protos.SessionKey{
			AccountServerId: accountID,
			MxToken:         "session-token",
		},
		RequestCount: reqCount,
	}
}

func expectPacketSession(pkt capturedPacket, session *plana.UserSession, initialCount int64, protocol protos.Protocol) {
	var header protos.RequestPacket
	pkt.decodeInto(&header)
	Expect(header.Protocol).To(Equal(protocol))
	Expect(header.AccountId).To(Equal(session.AccountServerId))
	Expect(header.SessionKey).NotTo(BeNil())
	Expect(header.SessionKey.AccountServerId).To(Equal(session.AccountServerId))
	Expect(header.SessionKey.MxToken).To(Equal(session.MxToken))
	Expect(header.Hash).To(Equal(initialCount | (int64(protocol) << 32)))
	Expect(session.RequestCount).To(Equal(initialCount + 1))
}

var _ = Describe("Search Builders", func() {
	var h *searchTestHarness

	BeforeEach(func() {
		h = newSearchTestHarness()
	})

	Describe("ClanService.Search", func() {
		It("isolates branched ByName, ByCode, and WithJoinOption queries while preserving mutual exclusivity", func() {
			ctx := context.Background()
			base := h.client.Clan.Search()
			byName := base.ByName("Alice")
			byCode := base.ByCode("ABC")

			_, err := byName.Execute(ctx, nil)
			Expect(err).NotTo(HaveOccurred())
			_, err = byCode.Execute(ctx, nil)
			Expect(err).NotTo(HaveOccurred())

			// Branch further with join option and switch between ByName/ByCode.
			withJoin := byName.WithJoinOption(flatdata.ClanJoinOptionPermission)
			switchedToCode := withJoin.ByCode("XYZ")
			switchedBackToName := switchedToCode.ByName("Bob")

			_, err = withJoin.Execute(ctx, nil)
			Expect(err).NotTo(HaveOccurred())
			_, err = switchedToCode.Execute(ctx, nil)
			Expect(err).NotTo(HaveOccurred())
			_, err = switchedBackToName.Execute(ctx, nil)
			Expect(err).NotTo(HaveOccurred())
			_, err = base.Execute(ctx, nil)
			Expect(err).NotTo(HaveOccurred())

			pkts := h.packets()
			Expect(pkts).To(HaveLen(6))

			var reqs [6]protos.ClanSearchRequest
			for i := range pkts {
				pkts[i].decodeInto(&reqs[i])
			}

			Expect(reqs[0].SearchString).To(Equal("Alice"))
			Expect(reqs[0].ClanUniqueCode).To(BeEmpty())
			Expect(reqs[0].ClanJoinOption).To(Equal(flatdata.ClanJoinOptionFree))

			Expect(reqs[1].SearchString).To(BeEmpty())
			Expect(reqs[1].ClanUniqueCode).To(Equal("ABC"))
			Expect(reqs[1].ClanJoinOption).To(Equal(flatdata.ClanJoinOptionFree))

			Expect(reqs[2].SearchString).To(Equal("Alice"))
			Expect(reqs[2].ClanUniqueCode).To(BeEmpty())
			Expect(reqs[2].ClanJoinOption).To(Equal(flatdata.ClanJoinOptionPermission))

			Expect(reqs[3].SearchString).To(BeEmpty())
			Expect(reqs[3].ClanUniqueCode).To(Equal("XYZ"))
			Expect(reqs[3].ClanJoinOption).To(Equal(flatdata.ClanJoinOptionPermission))

			Expect(reqs[4].SearchString).To(Equal("Bob"))
			Expect(reqs[4].ClanUniqueCode).To(BeEmpty())
			Expect(reqs[4].ClanJoinOption).To(Equal(flatdata.ClanJoinOptionPermission))

			Expect(reqs[5].SearchString).To(BeEmpty())
			Expect(reqs[5].ClanUniqueCode).To(BeEmpty())
			Expect(reqs[5].ClanJoinOption).To(Equal(flatdata.ClanJoinOptionFree))
		})

		It("does not leak session metadata when reused with a nil session", func() {
			ctx := context.Background()
			builder := h.client.Clan.Search().ByName("Alice")
			session := newSearchTestSession(4242, 7)

			_, err := builder.Execute(ctx, session)
			Expect(err).NotTo(HaveOccurred())
			_, err = builder.Execute(ctx, nil)
			Expect(err).NotTo(HaveOccurred())
			_, err = h.client.Clan.Search().ByName("Alice").Execute(ctx, nil)
			Expect(err).NotTo(HaveOccurred())

			pkts := h.packets()
			Expect(pkts).To(HaveLen(3))
			expectPacketSession(pkts[0], session, 7, protos.Protocol_Clan_Search)
			Expect(pkts[1].mxBytes).To(Equal(pkts[2].mxBytes))
			Expect(pkts[1].jsonMap()).NotTo(HaveKey("SessionKey"))
			Expect(pkts[1].jsonMap()).NotTo(HaveKey("AccountId"))
		})

		It("sends original criteria when reused after a failed request", func() {
			ctx := context.Background()
			builder := h.client.Clan.Search().ByCode("RETRY01").WithJoinOption(flatdata.ClanJoinOptionAll)

			h.failNext.Store(true)
			_, err := builder.Execute(ctx, nil)
			Expect(err).To(HaveOccurred())

			_, err = builder.Execute(ctx, nil)
			Expect(err).NotTo(HaveOccurred())

			pkts := h.packets()
			Expect(pkts).To(HaveLen(2))
			Expect(pkts[1].mxBytes).To(Equal(pkts[0].mxBytes))
		})
	})

	Describe("FriendService.Search", func() {
		It("isolates branched ByCode and WithLevelOption queries", func() {
			ctx := context.Background()
			base := h.client.Friend.Search()
			a := base.ByCode("FRIEND-A").WithLevelOption(flatdata.FriendSearchLevelOptionAll)
			b := base.ByCode("FRIEND-B").WithLevelOption(flatdata.FriendSearchLevelOptionLevel91To100)

			_, err := a.Execute(ctx, nil)
			Expect(err).NotTo(HaveOccurred())
			_, err = b.Execute(ctx, nil)
			Expect(err).NotTo(HaveOccurred())
			_, err = base.Execute(ctx, nil)
			Expect(err).NotTo(HaveOccurred())

			pkts := h.packets()
			Expect(pkts).To(HaveLen(3))

			var reqA, reqB, reqBase protos.FriendSearchRequest
			pkts[0].decodeInto(&reqA)
			pkts[1].decodeInto(&reqB)
			pkts[2].decodeInto(&reqBase)

			Expect(reqA.FriendCode).To(Equal("FRIEND-A"))
			Expect(reqA.LevelOption).To(Equal(flatdata.FriendSearchLevelOptionAll))

			Expect(reqB.FriendCode).To(Equal("FRIEND-B"))
			Expect(reqB.LevelOption).To(Equal(flatdata.FriendSearchLevelOptionLevel91To100))

			Expect(reqBase.FriendCode).To(BeEmpty())
			Expect(reqBase.LevelOption).To(Equal(flatdata.FriendSearchLevelOptionRecommend))
		})

		It("does not leak session metadata when reused with a nil session", func() {
			ctx := context.Background()
			builder := h.client.Friend.Search().ByCode("CODE123").WithLevelOption(flatdata.FriendSearchLevelOptionAll)
			session := newSearchTestSession(9001, 3)

			_, err := builder.Execute(ctx, session)
			Expect(err).NotTo(HaveOccurred())
			_, err = builder.Execute(ctx, nil)
			Expect(err).NotTo(HaveOccurred())
			_, err = h.client.Friend.Search().ByCode("CODE123").WithLevelOption(flatdata.FriendSearchLevelOptionAll).Execute(ctx, nil)
			Expect(err).NotTo(HaveOccurred())

			pkts := h.packets()
			Expect(pkts).To(HaveLen(3))
			expectPacketSession(pkts[0], session, 3, protos.Protocol_Friend_Search)
			Expect(pkts[1].mxBytes).To(Equal(pkts[2].mxBytes))
			Expect(pkts[1].jsonMap()).NotTo(HaveKey("SessionKey"))
			Expect(pkts[1].jsonMap()).NotTo(HaveKey("AccountId"))
		})
	})

	Describe("RaidService opponent search", func() {
		It("preserves zero rank/score vs nil and does not leak session metadata on reuse", func() {
			ctx := context.Background()
			rankZero := h.client.Raid.WithOpponentRank(0)
			session := newSearchTestSession(5555, 9)

			_, err := rankZero.Search(ctx, session)
			Expect(err).NotTo(HaveOccurred())
			_, err = rankZero.Search(ctx, nil)
			Expect(err).NotTo(HaveOccurred())
			_, err = h.client.Raid.WithOpponentRank(0).Search(ctx, nil)
			Expect(err).NotTo(HaveOccurred())
			_, err = h.client.Raid.WithOpponentScore(0).Search(ctx, nil)
			Expect(err).NotTo(HaveOccurred())

			pkts := h.packets()
			Expect(pkts).To(HaveLen(4))
			expectPacketSession(pkts[0], session, 9, protos.Protocol_Raid_OpponentList)
			Expect(pkts[1].mxBytes).To(Equal(pkts[2].mxBytes))

			rankMap := pkts[1].jsonMap()
			Expect(rankMap).To(HaveKeyWithValue("Rank", BeNumerically("==", 0)))
			Expect(rankMap).NotTo(HaveKey("Score"))
			Expect(rankMap).NotTo(HaveKey("SessionKey"))
			Expect(rankMap).NotTo(HaveKey("AccountId"))

			scoreMap := pkts[3].jsonMap()
			Expect(scoreMap).To(HaveKeyWithValue("Score", BeNumerically("==", 0)))
			Expect(scoreMap).NotTo(HaveKey("Rank"))
		})
	})

	Describe("EliminateRaidService opponent search", func() {
		It("applies Search options to the current request without leaking to subsequent calls", func() {
			ctx := context.Background()
			builder := h.client.EliminateRaid.WithOpponentRank(100)

			_, err := builder.Search(ctx, nil, func(req *protos.EliminateRaidOpponentListRequest) {
				group := int32(2)
				req.BossGroupIndex = &group
			})
			Expect(err).NotTo(HaveOccurred())

			_, err = builder.Search(ctx, nil)
			Expect(err).NotTo(HaveOccurred())

			pkts := h.packets()
			Expect(pkts).To(HaveLen(2))

			first := pkts[0].jsonMap()
			second := pkts[1].jsonMap()
			Expect(first).To(HaveKeyWithValue("BossGroupIndex", BeNumerically("==", 2)))
			Expect(second).NotTo(HaveKey("BossGroupIndex"))
		})

		It("isolates branched WithBossGroup queries and distinguishes zero from unset", func() {
			ctx := context.Background()
			base := h.client.EliminateRaid.WithOpponentRank(100)
			groupZero := base.WithBossGroup(0)
			groupTwo := base.WithBossGroup(2)

			_, err := base.Search(ctx, nil)
			Expect(err).NotTo(HaveOccurred())
			_, err = groupZero.Search(ctx, nil)
			Expect(err).NotTo(HaveOccurred())
			_, err = groupTwo.Search(ctx, nil)
			Expect(err).NotTo(HaveOccurred())
			_, err = h.client.EliminateRaid.WithOpponentScore(0).Search(ctx, nil)
			Expect(err).NotTo(HaveOccurred())

			pkts := h.packets()
			Expect(pkts).To(HaveLen(4))

			Expect(pkts[0].jsonMap()).NotTo(HaveKey("BossGroupIndex"))
			Expect(pkts[1].jsonMap()).To(HaveKeyWithValue("BossGroupIndex", BeNumerically("==", 0)))
			Expect(pkts[2].jsonMap()).To(HaveKeyWithValue("BossGroupIndex", BeNumerically("==", 2)))
			Expect(pkts[3].jsonMap()).To(HaveKeyWithValue("Score", BeNumerically("==", 0)))
			Expect(pkts[3].jsonMap()).NotTo(HaveKey("Rank"))
			Expect(pkts[3].jsonMap()).NotTo(HaveKey("BossGroupIndex"))
		})

		It("does not allow an option mutating existing pointer values to pollute the next request", func() {
			ctx := context.Background()
			builder := h.client.EliminateRaid.WithOpponentRank(100).WithBossGroup(1)

			_, err := builder.Search(ctx, nil, func(req *protos.EliminateRaidOpponentListRequest) {
				Expect(req.Rank).NotTo(BeNil())
				Expect(req.BossGroupIndex).NotTo(BeNil())
				*req.Rank = 999
				*req.BossGroupIndex = 7
			})
			Expect(err).NotTo(HaveOccurred())

			_, err = builder.Search(ctx, nil)
			Expect(err).NotTo(HaveOccurred())

			pkts := h.packets()
			Expect(pkts).To(HaveLen(2))

			var first, second protos.EliminateRaidOpponentListRequest
			pkts[0].decodeInto(&first)
			pkts[1].decodeInto(&second)

			Expect(first.Rank).NotTo(BeNil())
			Expect(*first.Rank).To(Equal(int64(999)))
			Expect(first.BossGroupIndex).NotTo(BeNil())
			Expect(*first.BossGroupIndex).To(Equal(int32(7)))

			Expect(second.Rank).NotTo(BeNil())
			Expect(*second.Rank).To(Equal(int64(100)))
			Expect(second.BossGroupIndex).NotTo(BeNil())
			Expect(*second.BossGroupIndex).To(Equal(int32(1)))
		})

		It("does not leak session metadata when reused with a nil session", func() {
			ctx := context.Background()
			builder := h.client.EliminateRaid.WithOpponentRank(42).WithBossGroup(1)
			session := newSearchTestSession(7777, 5)

			_, err := builder.Search(ctx, session)
			Expect(err).NotTo(HaveOccurred())
			_, err = builder.Search(ctx, nil)
			Expect(err).NotTo(HaveOccurred())
			_, err = h.client.EliminateRaid.WithOpponentRank(42).WithBossGroup(1).Search(ctx, nil)
			Expect(err).NotTo(HaveOccurred())

			pkts := h.packets()
			Expect(pkts).To(HaveLen(3))
			expectPacketSession(pkts[0], session, 5, protos.Protocol_EliminateRaid_OpponentList)
			Expect(pkts[1].mxBytes).To(Equal(pkts[2].mxBytes))
			Expect(pkts[1].jsonMap()).NotTo(HaveKey("SessionKey"))
			Expect(pkts[1].jsonMap()).NotTo(HaveKey("AccountId"))
		})

		It("applies direct GetOpponents options in order on a clone before populating protocol and session", func() {
			ctx := context.Background()
			origRank := int64(50)
			origGroup := int32(1)
			expectedOrigTime := protos.MxTime(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC))
			origTime := expectedOrigTime
			updatedTime := protos.MxTime(time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC))
			origPayload := plana.EliminateRaidOpponentListRequestWrapper{
				EliminateRaidOpponentListRequest: &protos.EliminateRaidOpponentListRequest{
					RequestPacket: protos.RequestPacket{
						ModifiedServerTime__DebugOnly: &origTime,
					},
					SearchType:     flatdata.RankingSearchTypeRank,
					Rank:           &origRank,
					BossGroupIndex: &origGroup,
				},
			}

			var order []string
			session := newSearchTestSession(8888, 11)
			_, err := h.client.EliminateRaid.GetOpponents(
				ctx,
				session,
				origPayload,
				func(req *protos.EliminateRaidOpponentListRequest) {
					order = append(order, "first")
					*req.Rank = 200
					*req.BossGroupIndex = 2
					req.IsUpper = true
					// Protocol and session should be populated after options run.
					req.Protocol = protos.Protocol_None
					req.SessionKey = &protos.SessionKey{AccountServerId: 1, MxToken: "stale"}
					*req.ModifiedServerTime__DebugOnly = updatedTime
				},
				func(req *protos.EliminateRaidOpponentListRequest) {
					order = append(order, "second")
					Expect(*req.Rank).To(Equal(int64(200)))
					*req.Rank = 300
					*req.BossGroupIndex = 3
				},
			)
			Expect(err).NotTo(HaveOccurred())
			Expect(order).To(Equal([]string{"first", "second"}))

			pkts := h.packets()
			Expect(pkts).To(HaveLen(1))

			var sent protos.EliminateRaidOpponentListRequest
			pkts[0].decodeInto(&sent)
			Expect(*sent.Rank).To(Equal(int64(300)))
			Expect(*sent.BossGroupIndex).To(Equal(int32(3)))
			Expect(sent.IsUpper).To(BeTrue())
			Expect(sent.Protocol).To(Equal(protos.Protocol_EliminateRaid_OpponentList))
			Expect(sent.AccountId).To(Equal(int64(8888)))
			Expect(sent.SessionKey).NotTo(BeNil())
			Expect(sent.SessionKey.MxToken).To(Equal("session-token"))
			Expect(sent.ModifiedServerTime__DebugOnly).NotTo(BeNil())
			Expect(sent.ModifiedServerTime__DebugOnly.Equal(updatedTime)).To(BeTrue())

			// Original payload must receive no writeback from options or packet population.
			Expect(*origPayload.Rank).To(Equal(int64(50)))
			Expect(*origPayload.BossGroupIndex).To(Equal(int32(1)))
			Expect(origPayload.IsUpper).To(BeFalse())
			Expect(origPayload.Protocol).To(Equal(protos.Protocol_None))
			Expect(origPayload.AccountId).To(Equal(int64(0)))
			Expect(origPayload.Hash).To(Equal(int64(0)))
			Expect(origPayload.SessionKey).To(BeNil())
			Expect(origPayload.ModifiedServerTime__DebugOnly).NotTo(BeNil())
			Expect(origPayload.ModifiedServerTime__DebugOnly.Equal(expectedOrigTime)).To(BeTrue())
			Expect(origTime.Equal(expectedOrigTime)).To(BeTrue())
		})

		It("does not write back to caller payload when GetOpponents fails to build the request", func() {
			ctx := context.Background()
			origRank := int64(75)
			origPayload := plana.EliminateRaidOpponentListRequestWrapper{
				EliminateRaidOpponentListRequest: &protos.EliminateRaidOpponentListRequest{
					SearchType: flatdata.RankingSearchTypeRank,
					Rank:       &origRank,
				},
			}

			// Invalid AES key length forces request creation (Processor.Process) to fail.
			badSession := &plana.UserSession{
				SessionKey: &protos.SessionKey{AccountServerId: 1234, MxToken: "tok"},
				ClientKeyBundle: plana.AESKeyBundle{
					Key: []byte{1, 2, 3},
					IV:  []byte{1, 2, 3},
				},
			}

			optRan := false
			_, err := h.client.EliminateRaid.GetOpponents(
				ctx,
				badSession,
				origPayload,
				func(req *protos.EliminateRaidOpponentListRequest) {
					optRan = true
					*req.Rank = 999
				},
			)
			Expect(err).To(HaveOccurred())
			Expect(optRan).To(BeTrue())
			Expect(h.packets()).To(BeEmpty())

			Expect(*origPayload.Rank).To(Equal(int64(75)))
			Expect(origPayload.Protocol).To(Equal(protos.Protocol_None))
			Expect(origPayload.SessionKey).To(BeNil())
			Expect(origPayload.AccountId).To(Equal(int64(0)))
		})

		It("preserves nil-payload rejection without sending a default request", func() {
			ctx := context.Background()
			optRan := false

			Expect(func() {
				_, _ = h.client.EliminateRaid.GetOpponents(
					ctx,
					nil,
					plana.EliminateRaidOpponentListRequestWrapper{},
					func(_ *protos.EliminateRaidOpponentListRequest) {
						optRan = true
					},
				)
			}).To(Panic())
			Expect(optRan).To(BeFalse())
			Expect(h.packets()).To(BeEmpty())
		})

		It("rejects an explicit nil option before transport while allowing omitted options", func() {
			ctx := context.Background()
			var nilOpt plana.EliminateRaidOpponentListOption

			// Direct GetOpponents: control succeeds with 1 POST and count increment; nil option panics before transport.
			directControlSession := newSearchTestSession(123, 5)
			_, err := h.client.EliminateRaid.GetOpponents(
				ctx,
				directControlSession,
				plana.EliminateRaidOpponentListRequestWrapper{
					EliminateRaidOpponentListRequest: &protos.EliminateRaidOpponentListRequest{},
				},
			)
			Expect(err).NotTo(HaveOccurred())
			Expect(h.packets()).To(HaveLen(1))
			Expect(directControlSession.RequestCount).To(Equal(int64(6)))

			directNilSession := newSearchTestSession(123, 5)
			Expect(func() {
				_, _ = h.client.EliminateRaid.GetOpponents(
					ctx,
					directNilSession,
					plana.EliminateRaidOpponentListRequestWrapper{
						EliminateRaidOpponentListRequest: &protos.EliminateRaidOpponentListRequest{},
					},
					nilOpt,
				)
			}).To(Panic())
			Expect(h.packets()).To(HaveLen(1))
			Expect(directNilSession.RequestCount).To(Equal(int64(5)))

			// Builder Search: control succeeds with 1 POST and count increment; nil option panics before transport.
			builderControlSession := newSearchTestSession(123, 5)
			_, err = h.client.EliminateRaid.WithOpponentRank(100).Search(ctx, builderControlSession)
			Expect(err).NotTo(HaveOccurred())
			Expect(h.packets()).To(HaveLen(2))
			Expect(builderControlSession.RequestCount).To(Equal(int64(6)))

			builderNilSession := newSearchTestSession(123, 5)
			Expect(func() {
				_, _ = h.client.EliminateRaid.WithOpponentRank(100).Search(ctx, builderNilSession, nilOpt)
			}).To(Panic())
			Expect(h.packets()).To(HaveLen(2))
			Expect(builderNilSession.RequestCount).To(Equal(int64(5)))
		})
	})

	Describe("Concurrent builder reuse", func() {
		It("safely executes shared search builders concurrently across goroutines", func() {
			ctx := context.Background()
			clanBase := h.client.Clan.Search()
			friendBase := h.client.Friend.Search()
			raidBase := h.client.Raid.WithOpponentRank(10)
			elimBase := h.client.EliminateRaid.WithOpponentRank(20)

			var wg sync.WaitGroup
			for i := range 4 {
				wg.Add(4)
				go func(idx int) {
					defer GinkgoRecover()
					defer wg.Done()
					if idx%2 == 0 {
						_, err := clanBase.ByName("Alice").Execute(ctx, nil)
						Expect(err).NotTo(HaveOccurred())
					} else {
						_, err := clanBase.ByCode("ABC").Execute(ctx, nil)
						Expect(err).NotTo(HaveOccurred())
					}
				}(i)
				go func(idx int) {
					defer GinkgoRecover()
					defer wg.Done()
					_, err := friendBase.ByCode("F"+string(rune('A'+idx))).Execute(ctx, nil)
					Expect(err).NotTo(HaveOccurred())
				}(i)
				go func() {
					defer GinkgoRecover()
					defer wg.Done()
					_, err := raidBase.Search(ctx, nil)
					Expect(err).NotTo(HaveOccurred())
				}()
				go func(idx int) {
					defer GinkgoRecover()
					defer wg.Done()
					_, err := elimBase.WithBossGroup(int32(idx)).Search(ctx, nil)
					Expect(err).NotTo(HaveOccurred())
				}(i)
			}
			wg.Wait()
			Expect(h.packets()).To(HaveLen(16))
			h.reset()
		})
	})
})
