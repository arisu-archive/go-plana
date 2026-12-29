package plana_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"

	"github.com/arisu-archive/plana-protos/protos"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/arisu-archive/go-plana/v2/plana"
)

var _ = Describe("Request cancellation", func() {
	It("propagates the request context through Client.Do", func() {
		ctx, cancel := context.WithCancel(context.Background())
		DeferCleanup(cancel)

		transportErr := errors.New("request context was not canceled")
		client := plana.NewClient(nil, &http.Client{
			Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
				cancel()
				select {
				case <-req.Context().Done():
					return nil, req.Context().Err()
				default:
					return nil, transportErr
				}
			}),
		})

		client.GatewayURL = &url.URL{Scheme: "https", Host: "example.invalid"}
		request, err := client.R().WithGatewayBypass().Gateway(
			ctx,
			protos.Protocol_Queuing_GetTicket,
			plana.QueuingGetAuthTicketRequestWrapper{
				QueuingGetAuthTicketRequest: &protos.QueuingGetAuthTicketRequest{},
			},
		)
		Expect(err).NotTo(HaveOccurred())

		_, err = client.Do(request, nil)
		Expect(errors.Is(err, context.Canceled)).To(BeTrue(), "Client.Do() error = %v", err)
	})
})

var _ = Describe("Request URLs", func() {
	It("joins the gateway endpoint to the configured base path", func() {
		gatewayURL, err := url.Parse("https://example.invalid/custom-api/")
		Expect(err).NotTo(HaveOccurred())

		client := plana.NewClient(nil, nil)
		client.GatewayURL = gatewayURL
		request, err := client.R().WithGatewayBypass().Gateway(
			context.Background(),
			protos.Protocol_Queuing_GetTicket,
			plana.QueuingGetAuthTicketRequestWrapper{
				QueuingGetAuthTicketRequest: &protos.QueuingGetAuthTicketRequest{},
			},
		)
		Expect(err).NotTo(HaveOccurred())
		Expect(request.URL.String()).To(Equal("https://example.invalid/custom-api/gateway"))
	})
})

var _ = Describe("Client.Do response lifecycle", func() {
	Describe("successful responses", func() {
		It("decodes a plain JSON response, preserves status and headers, increments request count, and closes the original body once", func() {
			envelope := marshalEnvelope("Queuing_GetTicket", &protos.QueuingGetAuthTicketResponse{
				ResponsePacket: protos.ResponsePacket{ServerTimeTicks: 1001},
				AuthTicket:     "ticket-plain",
			})

			client, closeCount := newTrackedServerClient(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("X-Plana-Trace", "plain-trace")
				w.WriteHeader(http.StatusAccepted)
				_, _ = w.Write(envelope)
			})

			session := newTestSession(5, false)
			req := newTestGatewayRequest(client, session)

			result := new(protos.QueuingGetAuthTicketResponse)
			resp, err := client.Do(req, result)
			Expect(err).NotTo(HaveOccurred())
			Expect(resp).NotTo(BeNil())
			Expect(resp.StatusCode).To(Equal(http.StatusAccepted))
			Expect(resp.Header.Get("X-Plana-Trace")).To(Equal("plain-trace"))
			Expect(result.AuthTicket).To(Equal("ticket-plain"))
			Expect(result.ServerTimeTicks).To(Equal(int64(1001)))
			Expect(session.RequestCount).To(Equal(int64(6)))
			Expect(closeCount.Load()).To(Equal(int32(1)))
		})

		It("decompresses a gzip response, preserves status and headers, increments request count, and closes the original body once", func() {
			envelope := marshalEnvelope("Queuing_GetTicket", &protos.QueuingGetAuthTicketResponse{
				ResponsePacket: protos.ResponsePacket{ServerTimeTicks: 2002},
				AuthTicket:     "ticket-gzip",
			})
			compressed := gzipBytes(envelope)

			client, closeCount := newTrackedServerClient(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Encoding", "gzip")
				w.Header().Set("X-Plana-Trace", "gzip-trace")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write(compressed)
			})

			session := newTestSession(5, false)
			req := newTestGatewayRequest(client, session)

			result := new(protos.QueuingGetAuthTicketResponse)
			resp, err := client.Do(req, result)
			Expect(err).NotTo(HaveOccurred())
			Expect(resp).NotTo(BeNil())
			Expect(resp.StatusCode).To(Equal(http.StatusOK))
			Expect(resp.Header.Get("X-Plana-Trace")).To(Equal("gzip-trace"))
			Expect(resp.Header.Get("Content-Encoding")).To(Equal("gzip"))
			Expect(result.AuthTicket).To(Equal("ticket-gzip"))
			Expect(result.ServerTimeTicks).To(Equal(int64(2002)))
			Expect(session.RequestCount).To(Equal(int64(6)))
			Expect(closeCount.Load()).To(Equal(int32(1)))
		})

		It("decrypts a plain encrypted response, preserves status and headers, increments request count, and closes the original body once", func() {
			session := newTestSession(10, true)
			envelope := marshalEnvelope("Queuing_GetTicket", &protos.QueuingGetAuthTicketResponse{
				ResponsePacket: protos.ResponsePacket{ServerTimeTicks: 3003},
				AuthTicket:     "ticket-encrypted",
			})
			encoded := encryptBase64(envelope, session.ClientKeyBundle)

			client, closeCount := newTrackedServerClient(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("X-Plana-Trace", "encrypted-trace")
				w.WriteHeader(http.StatusOK)
				_, _ = io.WriteString(w, encoded)
			})

			req := newTestGatewayRequest(client, session)

			result := new(protos.QueuingGetAuthTicketResponse)
			resp, err := client.Do(req, result)
			Expect(err).NotTo(HaveOccurred())
			Expect(resp).NotTo(BeNil())
			Expect(resp.StatusCode).To(Equal(http.StatusOK))
			Expect(resp.Header.Get("X-Plana-Trace")).To(Equal("encrypted-trace"))
			Expect(result.AuthTicket).To(Equal("ticket-encrypted"))
			Expect(result.ServerTimeTicks).To(Equal(int64(3003)))
			Expect(session.RequestCount).To(Equal(int64(11)))
			Expect(closeCount.Load()).To(Equal(int32(1)))
		})

		It("decompresses and decrypts a gzip encrypted response and closes the original body once", func() {
			session := newTestSession(10, true)
			envelope := marshalEnvelope("Queuing_GetTicket", &protos.QueuingGetAuthTicketResponse{
				ResponsePacket: protos.ResponsePacket{ServerTimeTicks: 4004},
				AuthTicket:     "ticket-gzip-encrypted",
			})
			compressed := gzipBytes([]byte(encryptBase64(envelope, session.ClientKeyBundle)))

			client, closeCount := newTrackedServerClient(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Encoding", "gzip")
				w.Header().Set("X-Plana-Trace", "gzip-encrypted-trace")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write(compressed)
			})

			req := newTestGatewayRequest(client, session)

			result := new(protos.QueuingGetAuthTicketResponse)
			resp, err := client.Do(req, result)
			Expect(err).NotTo(HaveOccurred())
			Expect(resp).NotTo(BeNil())
			Expect(resp.StatusCode).To(Equal(http.StatusOK))
			Expect(resp.Header.Get("X-Plana-Trace")).To(Equal("gzip-encrypted-trace"))
			Expect(result.AuthTicket).To(Equal("ticket-gzip-encrypted"))
			Expect(result.ServerTimeTicks).To(Equal(int64(4004)))
			Expect(session.RequestCount).To(Equal(int64(11)))
			Expect(closeCount.Load()).To(Equal(int32(1)))
		})
	})

	Describe("failure paths before request count increment", func() {
		It("closes the original body once without incrementing request count on invalid gzip header", func() {
			client, closeCount := newTrackedServerClient(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Encoding", "gzip")
				w.WriteHeader(http.StatusOK)
				_, _ = io.WriteString(w, "not-a-gzip-stream")
			})

			session := newTestSession(7, false)
			req := newTestGatewayRequest(client, session)

			_, err := client.Do(req, new(protos.QueuingGetAuthTicketResponse))
			Expect(err).To(HaveOccurred())
			Expect(errors.Is(err, gzip.ErrHeader)).To(BeTrue(), "Client.Do() error = %v", err)
			Expect(session.RequestCount).To(Equal(int64(7)))
			Expect(closeCount.Load()).To(Equal(int32(1)))
		})

		It("closes the original body once without incrementing request count on encrypted ciphertext read failure", func() {
			readErr := errors.New("simulated ciphertext read failure")
			var closeCount atomic.Int32

			client := plana.NewClient(nil, &http.Client{
				Transport: roundTripperFunc(func(_ *http.Request) (*http.Response, error) {
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     make(http.Header),
						Body:       &errReadCloser{err: readErr, closeCount: &closeCount},
					}, nil
				}),
			})
			client.GatewayURL = &url.URL{Scheme: "https", Host: "example.invalid"}

			session := newTestSession(7, true)
			req := newTestGatewayRequest(client, session)

			_, err := client.Do(req, new(protos.QueuingGetAuthTicketResponse))
			Expect(err).To(HaveOccurred())
			Expect(errors.Is(err, readErr)).To(BeTrue(), "Client.Do() error = %v", err)
			Expect(session.RequestCount).To(Equal(int64(7)))
			Expect(closeCount.Load()).To(Equal(int32(1)))
		})

		It("closes the original body once without incrementing request count on truncated gzip encrypted ciphertext", func() {
			session := newTestSession(7, true)
			envelope := marshalEnvelope("Queuing_GetTicket", &protos.QueuingGetAuthTicketResponse{
				AuthTicket: "never-decoded",
			})
			fullGzip := gzipBytes([]byte(encryptBase64(envelope, session.ClientKeyBundle)))
			truncatedGzip := fullGzip[:len(fullGzip)-6]

			client, closeCount := newTrackedServerClient(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Encoding", "gzip")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write(truncatedGzip)
			})

			req := newTestGatewayRequest(client, session)

			_, err := client.Do(req, new(protos.QueuingGetAuthTicketResponse))
			Expect(err).To(HaveOccurred())
			Expect(errors.Is(err, io.ErrUnexpectedEOF)).To(BeTrue(), "Client.Do() error = %v", err)
			Expect(session.RequestCount).To(Equal(int64(7)))
			Expect(closeCount.Load()).To(Equal(int32(1)))
		})

		It("closes the original body once without incrementing request count on encrypted base64 decode failure", func() {
			session := newTestSession(7, true)
			client, closeCount := newTrackedServerClient(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
				_, _ = io.WriteString(w, "%%%not-valid-base64%%%")
			})

			req := newTestGatewayRequest(client, session)

			_, err := client.Do(req, new(protos.QueuingGetAuthTicketResponse))
			Expect(err).To(HaveOccurred())
			var corruptErr base64.CorruptInputError
			Expect(errors.As(err, &corruptErr)).To(BeTrue(), "Client.Do() error = %v", err)
			Expect(session.RequestCount).To(Equal(int64(7)))
			Expect(closeCount.Load()).To(Equal(int32(1)))
		})

		It("closes the original body once without incrementing request count on decryption failure", func() {
			session := newTestSession(7, true)
			badPadBlock := bytes.Repeat([]byte{0x20}, aes.BlockSize)
			encoded := encryptRawBlockBase64(badPadBlock, session.ClientKeyBundle)

			client, closeCount := newTrackedServerClient(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
				_, _ = io.WriteString(w, encoded)
			})

			req := newTestGatewayRequest(client, session)

			_, err := client.Do(req, new(protos.QueuingGetAuthTicketResponse))
			Expect(err).To(HaveOccurred())
			Expect(errors.Is(err, plana.ErrInvalidPadding)).To(BeTrue(), "Client.Do() error = %v", err)
			Expect(session.RequestCount).To(Equal(int64(7)))
			Expect(closeCount.Load()).To(Equal(int32(1)))
		})
	})

	Describe("failure paths after request count increment", func() {
		It("increments request count once and closes the original body once on truncated unencrypted gzip body", func() {
			envelope := marshalEnvelope("Queuing_GetTicket", &protos.QueuingGetAuthTicketResponse{
				AuthTicket: "truncated-gzip",
			})
			fullGzip := gzipBytes(envelope)
			truncatedGzip := fullGzip[:len(fullGzip)-6]

			client, closeCount := newTrackedServerClient(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Encoding", "gzip")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write(truncatedGzip)
			})

			session := newTestSession(7, false)
			req := newTestGatewayRequest(client, session)

			_, err := client.Do(req, new(protos.QueuingGetAuthTicketResponse))
			Expect(err).To(HaveOccurred())
			Expect(errors.Is(err, io.ErrUnexpectedEOF)).To(BeTrue(), "Client.Do() error = %v", err)
			Expect(session.RequestCount).To(Equal(int64(8)))
			Expect(closeCount.Load()).To(Equal(int32(1)))
		})

		It("increments request count once and closes the original body once on JSON deserialization failure", func() {
			compressed := gzipBytes([]byte("{invalid-json"))

			client, closeCount := newTrackedServerClient(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Encoding", "gzip")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write(compressed)
			})

			session := newTestSession(7, false)
			req := newTestGatewayRequest(client, session)

			_, err := client.Do(req, new(protos.QueuingGetAuthTicketResponse))
			Expect(err).To(HaveOccurred())
			var syntaxErr *json.SyntaxError
			Expect(errors.As(err, &syntaxErr)).To(BeTrue(), "Client.Do() error = %v", err)
			Expect(session.RequestCount).To(Equal(int64(8)))
			Expect(closeCount.Load()).To(Equal(int32(1)))
		})

		It("increments request count once, closes the original body once, and returns ErrWebAPIError on API error", func() {
			envelope := marshalEnvelope("Error", &protos.ErrorPacket{
				ErrorCode: protos.WebAPIErrorCode_InternalServerError,
				Reason:    "maintenance",
			})
			compressed := gzipBytes(envelope)

			client, closeCount := newTrackedServerClient(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Encoding", "gzip")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write(compressed)
			})

			session := newTestSession(7, false)
			_, err := client.Raid.Lobby(context.Background(), session)
			Expect(err).To(HaveOccurred())

			var sessionErr *plana.InvalidSessionError
			var apiErr *plana.ErrWebAPIError
			Expect(errors.As(err, &sessionErr)).To(BeFalse())
			Expect(errors.As(err, &apiErr)).To(BeTrue(), "Raid.Lobby() error = %v", err)
			Expect(apiErr.Code()).To(Equal(protos.WebAPIErrorCode_InternalServerError))
			Expect(apiErr.Packet.Reason).To(Equal("maintenance"))
			Expect(session.RequestCount).To(Equal(int64(8)))
			Expect(closeCount.Load()).To(Equal(int32(1)))
		})

		It("increments request count once, closes the original body once, and preserves two-layer InvalidSessionError wrapping ErrWebAPIError", func() {
			envelope := marshalEnvelope("Error", &protos.ErrorPacket{
				ErrorCode: protos.WebAPIErrorCode_InvalidSession,
				Reason:    "session expired",
			})
			compressed := gzipBytes(envelope)

			client, closeCount := newTrackedServerClient(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Encoding", "gzip")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write(compressed)
			})

			session := newTestSession(7, false)
			_, err := client.Raid.Lobby(context.Background(), session)
			Expect(err).To(HaveOccurred())

			var sessionErr *plana.InvalidSessionError
			var apiErr *plana.ErrWebAPIError
			Expect(errors.As(err, &sessionErr)).To(BeTrue(), "Raid.Lobby() error = %v", err)
			Expect(sessionErr.Code()).To(Equal(protos.WebAPIErrorCode_InvalidSession))
			Expect(errors.As(err, &apiErr)).To(BeTrue(), "Raid.Lobby() error = %v", err)
			Expect(apiErr.Code()).To(Equal(protos.WebAPIErrorCode_InvalidSession))
			Expect(apiErr.Packet.Reason).To(Equal("session expired"))
			Expect(session.RequestCount).To(Equal(int64(8)))
			Expect(closeCount.Load()).To(Equal(int32(1)))
		})
	})
})

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

type trackingReadCloser struct {
	io.ReadCloser
	closeCount *atomic.Int32
}

func (t *trackingReadCloser) Close() error {
	t.closeCount.Add(1)
	return t.ReadCloser.Close()
}

type bodyTrackingTransport struct {
	base       http.RoundTripper
	closeCount *atomic.Int32
}

func (t *bodyTrackingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := t.base.RoundTrip(req)
	if err != nil || resp == nil || resp.Body == nil {
		return resp, err
	}
	resp.Body = &trackingReadCloser{
		ReadCloser: resp.Body,
		closeCount: t.closeCount,
	}
	return resp, nil
}

type errReadCloser struct {
	err        error
	closeCount *atomic.Int32
}

func (e *errReadCloser) Read([]byte) (int, error) {
	return 0, e.err
}

func (e *errReadCloser) Close() error {
	e.closeCount.Add(1)
	return nil
}

func newTrackedServerClient(handler http.HandlerFunc) (*plana.Client, *atomic.Int32) {
	ts := httptest.NewServer(handler)
	DeferCleanup(ts.Close)

	baseURL, err := url.Parse(ts.URL)
	Expect(err).NotTo(HaveOccurred())

	closeCount := new(atomic.Int32)
	httpClient := ts.Client()
	httpClient.Transport = &bodyTrackingTransport{
		base:       httpClient.Transport,
		closeCount: closeCount,
	}

	client := plana.NewClient(nil, httpClient)
	client.GatewayURL = baseURL
	client.GameURL = baseURL
	return client, closeCount
}

func newTestSession(requestCount int64, encrypted bool) *plana.UserSession {
	session := &plana.UserSession{
		SessionKey: &protos.SessionKey{
			AccountServerId: 42,
			MxToken:         "test-token",
		},
		RequestCount: requestCount,
	}
	if encrypted {
		session.ClientKeyBundle = plana.AESKeyBundle{
			Key: []byte("0123456789abcdef"),
			IV:  []byte("fedcba9876543210"),
		}
		session.ServerKeyBundle = plana.AESKeyBundle{
			Key: []byte("abcdef0123456789"),
			IV:  []byte("0123456789fedcba"),
		}
	}
	return session
}

func newTestGatewayRequest(client *plana.Client, session *plana.UserSession) *plana.Request {
	req, err := client.R().WithSession(session).WithGatewayBypass().Gateway(
		context.Background(),
		protos.Protocol_Queuing_GetTicket,
		plana.QueuingGetAuthTicketRequestWrapper{
			QueuingGetAuthTicketRequest: &protos.QueuingGetAuthTicketRequest{},
		},
	)
	Expect(err).NotTo(HaveOccurred())
	return req
}

func marshalEnvelope(protocol string, packet any) []byte {
	packetBytes, err := json.Marshal(packet)
	Expect(err).NotTo(HaveOccurred())

	envelopeBytes, err := json.Marshal(plana.ResponseData{
		Protocol: protocol,
		Packet:   string(packetBytes),
	})
	Expect(err).NotTo(HaveOccurred())
	return envelopeBytes
}

func gzipBytes(data []byte) []byte {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	_, err := gz.Write(data)
	Expect(err).NotTo(HaveOccurred())
	Expect(gz.Close()).To(Succeed())
	return buf.Bytes()
}

func encryptBase64(plaintext []byte, bundle plana.AESKeyBundle) string {
	block, err := aes.NewCipher(bundle.Key)
	Expect(err).NotTo(HaveOccurred())

	pad := block.BlockSize() - len(plaintext)%block.BlockSize()
	padded := make([]byte, len(plaintext)+pad)
	copy(padded, plaintext)
	for i := len(plaintext); i < len(padded); i++ {
		padded[i] = byte(pad)
	}
	return encryptRawBlockBase64(padded, bundle)
}

func encryptRawBlockBase64(raw []byte, bundle plana.AESKeyBundle) string {
	block, err := aes.NewCipher(bundle.Key)
	Expect(err).NotTo(HaveOccurred())

	ciphertext := make([]byte, len(raw))
	cipher.NewCBCEncrypter(block, bundle.IV).CryptBlocks(ciphertext, raw)
	return base64.StdEncoding.EncodeToString(ciphertext)
}
