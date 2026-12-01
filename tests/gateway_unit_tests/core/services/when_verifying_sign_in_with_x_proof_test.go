package services_test

import (
	"context"
	"strings"
	"testing"
	"time"

	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/x402"
	"github.com/6022-labs/agentic-agent-node/src/gateway/core/models"
	"github.com/6022-labs/agentic-agent-node/src/gateway/core/services"
	core_interfaces "github.com/6022-labs/agentic-agent-node/src/gateway/core/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	core_mocks "github.com/6022-labs/agentic-agent-node/tests/gateway_mocks/core_mocks/services_mocks/interfaces_mocks"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

// siwxSignature is well-formed; the mocked recovery decides whom it belongs to.
var siwxSignature = "0x" + strings.Repeat("ab", 65)

type WhenVerifyingSignInWithXProofTestingSuite struct {
	sut        *services.SignInWithXVerifier
	challenger *services.SignInWithXChallenger

	mockSignatureVerifier      *core_mocks.MockSignatureVerifierInterface
	mockBlockchainConfigClient *core_mocks.MockBlockchainConfigClientInterface
}

func WhenVerifyingSignInWithXProofBeforeEach(t *testing.T) *WhenVerifyingSignInWithXProofTestingSuite {
	mockController := gomock.NewController(t)

	mockSignatureVerifier := core_mocks.NewMockSignatureVerifierInterface(mockController)
	mockBlockchainConfigClient := core_mocks.NewMockBlockchainConfigClientInterface(mockController)

	return &WhenVerifyingSignInWithXProofTestingSuite{
		sut: services.NewSignInWithXVerifier(
			siwxJwtSettings(),
			siwxGatewaySettings(),
			siwxAgentIdentitySettings(),
			siwxSignInWithXSettings(),
			mockSignatureVerifier,
		),
		challenger: services.NewSignInWithXChallenger(
			siwxJwtSettings(),
			siwxGatewaySettings(),
			siwxAgentIdentitySettings(),
			siwxSignInWithXSettings(),
			mockBlockchainConfigClient,
		),
		mockSignatureVerifier:      mockSignatureVerifier,
		mockBlockchainConfigClient: mockBlockchainConfigClient,
	}
}

// proof answers a challenge this gateway just issued.
func (s *WhenVerifyingSignInWithXProofTestingSuite) proof(t *testing.T, address common.Address) *x402.SignInWithXProof {
	t.Helper()
	s.mockBlockchainConfigClient.EXPECT().
		Get(gomock.Any()).
		Return(&models.ExternalBlockchainConfigPayload{EvmChains: map[string]models.ExternalEvmChainConfig{"8453": {}}}, nil)
	challenge, err := s.challenger.Challenge(context.Background(), siwxRoutePath)
	assert.NoError(t, err)
	return &x402.SignInWithXProof{
		SignInWithXInfo: challenge.Info,
		Address:         address.Hex(),
		ChainId:         "eip155:8453",
		Type:            x402.SignInWithXTypeEip191,
		Signature:       siwxSignature,
	}
}

func (s *WhenVerifyingSignInWithXProofTestingSuite) verify(
	t *testing.T,
	proof *x402.SignInWithXProof,
) (*core_interfaces.SignInWithXIdentity, error) {
	t.Helper()
	header, err := x402.EncodeBase64Json(proof)
	assert.NoError(t, err)
	return s.sut.Verify(siwxRoutePath, header)
}

func (s *WhenVerifyingSignInWithXProofTestingSuite) assertRefused(
	t *testing.T,
	identity *core_interfaces.SignInWithXIdentity,
	err error,
	code string,
) {
	t.Helper()
	assert.Nil(t, identity)
	var unauthorizedError *apperrors.UnauthorizedError
	if assert.ErrorAs(t, err, &unauthorizedError) {
		assert.Equal(t, code, unauthorizedError.Code)
	}
}

func TestWhenVerifyingSignInWithXProof(t *testing.T) {
	t.Parallel()

	t.Run("Given a header that is not base64 JSON", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse it as malformed", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingSignInWithXProofBeforeEach(t)

			identity, err := suite.sut.Verify(siwxRoutePath, "not base64!")

			suite.assertRefused(t, identity, err, "invalid_siwx_malformed_signature")
		})
	})

	t.Run("Given a proof for another domain", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse it as a domain mismatch", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingSignInWithXProofBeforeEach(t)
			proof := suite.proof(t, common_tests.RandomEthAddress())
			proof.Domain = "evil.example.com"

			identity, err := suite.verify(t, proof)

			suite.assertRefused(t, identity, err, "invalid_siwx_domain_mismatch")
		})
	})

	t.Run("Given a proof for another route", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse it as a uri mismatch", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingSignInWithXProofBeforeEach(t)
			proof := suite.proof(t, common_tests.RandomEthAddress())
			header, err := x402.EncodeBase64Json(proof)
			assert.NoError(t, err)

			identity, err := suite.sut.Verify("/responses", header)

			suite.assertRefused(t, identity, err, "invalid_siwx_uri_mismatch")
		})
	})

	t.Run("Given an issuedAt that is not a time", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse it as an invalid issuedAt", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingSignInWithXProofBeforeEach(t)
			proof := suite.proof(t, common_tests.RandomEthAddress())
			proof.IssuedAt = "yesterday"

			identity, err := suite.verify(t, proof)

			suite.assertRefused(t, identity, err, "invalid_siwx_issued_at")
		})
	})

	t.Run("Given an issuedAt in the future", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse it as issued in the future", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingSignInWithXProofBeforeEach(t)
			proof := suite.proof(t, common_tests.RandomEthAddress())
			proof.IssuedAt = time.Now().Add(time.Hour).UTC().Format(time.RFC3339)

			identity, err := suite.verify(t, proof)

			suite.assertRefused(t, identity, err, "invalid_siwx_issued_at_in_future")
		})
	})

	t.Run("Given an issuedAt older than the challenge ttl", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse it as too old", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingSignInWithXProofBeforeEach(t)
			proof := suite.proof(t, common_tests.RandomEthAddress())
			proof.IssuedAt = time.Now().Add(-time.Hour).UTC().Format(time.RFC3339)

			identity, err := suite.verify(t, proof)

			suite.assertRefused(t, identity, err, "invalid_siwx_issued_at_too_old")
		})
	})

	t.Run("Given a proof without an expirationTime", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse it as an invalid expirationTime", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingSignInWithXProofBeforeEach(t)
			proof := suite.proof(t, common_tests.RandomEthAddress())
			proof.ExpirationTime = ""

			identity, err := suite.verify(t, proof)

			suite.assertRefused(t, identity, err, "invalid_siwx_expiration_time")
		})
	})

	t.Run("Given an expirationTime that has passed", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse it as expired", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingSignInWithXProofBeforeEach(t)
			proof := suite.proof(t, common_tests.RandomEthAddress())
			proof.ExpirationTime = time.Now().Add(-time.Second).UTC().Format(time.RFC3339)

			identity, err := suite.verify(t, proof)

			suite.assertRefused(t, identity, err, "invalid_siwx_expired")
		})
	})

	t.Run("Given a notBefore that is not a time", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse it as an invalid notBefore", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingSignInWithXProofBeforeEach(t)
			proof := suite.proof(t, common_tests.RandomEthAddress())
			proof.NotBefore = "soon"

			identity, err := suite.verify(t, proof)

			suite.assertRefused(t, identity, err, "invalid_siwx_not_before")
		})
	})

	t.Run("Given a notBefore in the future", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse it as not yet valid", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingSignInWithXProofBeforeEach(t)
			proof := suite.proof(t, common_tests.RandomEthAddress())
			proof.NotBefore = time.Now().Add(time.Hour).UTC().Format(time.RFC3339)

			identity, err := suite.verify(t, proof)

			suite.assertRefused(t, identity, err, "invalid_siwx_not_yet_valid")
		})
	})

	t.Run("Given a chain outside the eip155 namespace", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse it as an unsupported chain", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingSignInWithXProofBeforeEach(t)
			proof := suite.proof(t, common_tests.RandomEthAddress())
			proof.ChainId = "solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp"

			identity, err := suite.verify(t, proof)

			suite.assertRefused(t, identity, err, "invalid_siwx_unsupported_chain")
		})
	})

	t.Run("Given a signature type other than eip191", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse it as an unsupported chain", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingSignInWithXProofBeforeEach(t)
			proof := suite.proof(t, common_tests.RandomEthAddress())
			proof.Type = "eip1271"

			identity, err := suite.verify(t, proof)

			suite.assertRefused(t, identity, err, "invalid_siwx_unsupported_chain")
		})
	})

	t.Run("Given an eip155 chainId that is not a number", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse it as an invalid chainId", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingSignInWithXProofBeforeEach(t)
			proof := suite.proof(t, common_tests.RandomEthAddress())
			proof.ChainId = "eip155:base"

			identity, err := suite.verify(t, proof)

			suite.assertRefused(t, identity, err, "invalid_siwx_chain_id")
		})
	})

	t.Run("Given a proof whose fields differ from the issued challenge", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse its nonce", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingSignInWithXProofBeforeEach(t)
			proof := suite.proof(t, common_tests.RandomEthAddress())
			proof.Statement = "Sign in to drain your wallet"

			identity, err := suite.verify(t, proof)

			suite.assertRefused(t, identity, err, "invalid_siwx_nonce")
		})
	})

	t.Run("Given a nonce this gateway never issued", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse its nonce", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingSignInWithXProofBeforeEach(t)
			proof := suite.proof(t, common_tests.RandomEthAddress())
			proof.Nonce = "0123456789abcdef0123456789abcdef"

			identity, err := suite.verify(t, proof)

			suite.assertRefused(t, identity, err, "invalid_siwx_nonce")
		})
	})

	t.Run("Given an issued nonce whose seal is spelled in uppercase", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse its nonce", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingSignInWithXProofBeforeEach(t)
			proof := suite.proof(t, common_tests.RandomEthAddress())
			// A seal of digits only has no uppercase spelling, so draw until it holds a letter.
			for strings.ToUpper(proof.Nonce[16:]) == proof.Nonce[16:] {
				proof = suite.proof(t, common_tests.RandomEthAddress())
			}
			proof.Nonce = proof.Nonce[:16] + strings.ToUpper(proof.Nonce[16:])

			identity, err := suite.verify(t, proof)

			suite.assertRefused(t, identity, err, "invalid_siwx_nonce")
		})
	})

	t.Run("Given a signature of the wrong length", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse it as malformed", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingSignInWithXProofBeforeEach(t)
			proof := suite.proof(t, common_tests.RandomEthAddress())
			proof.Signature = "0x1234"

			identity, err := suite.verify(t, proof)

			suite.assertRefused(t, identity, err, "invalid_siwx_malformed_signature")
		})
	})

	t.Run("Given a signature another wallet made", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenVerifyingSignInWithXProofTestingSuite) {
			suite.mockSignatureVerifier.EXPECT().
				Recover(gomock.Any(), siwxSignature).
				Return(common_tests.RandomEthAddress(), nil).
				Times(1)
		}

		t.Run("Should refuse the signature", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingSignInWithXProofBeforeEach(t)
			initSuite(suite)
			proof := suite.proof(t, common_tests.RandomEthAddress())

			identity, err := suite.verify(t, proof)

			suite.assertRefused(t, identity, err, "invalid_siwx_signature")
		})
	})

	t.Run("Given a valid proof", func(t *testing.T) {
		t.Parallel()

		signer := common_tests.RandomEthAddress()

		t.Run("Should check the signature over the EIP-4361 message", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingSignInWithXProofBeforeEach(t)
			proof := suite.proof(t, signer)
			suite.mockSignatureVerifier.EXPECT().
				Recover(x402.BuildSignInWithXMessage(&proof.SignInWithXInfo, signer.Hex(), 8453), siwxSignature).
				Return(signer, nil).
				Times(1)

			_, err := suite.verify(t, proof)

			assert.NoError(t, err)
		})

		t.Run("Should return the signer, the nonce and when the proof expires", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingSignInWithXProofBeforeEach(t)
			proof := suite.proof(t, signer)
			suite.mockSignatureVerifier.EXPECT().Recover(gomock.Any(), siwxSignature).Return(signer, nil).Times(1)

			identity, err := suite.verify(t, proof)

			assert.NoError(t, err)
			expiresAt, parseErr := time.Parse(time.RFC3339, proof.ExpirationTime)
			assert.NoError(t, parseErr)
			assert.Equal(t, &core_interfaces.SignInWithXIdentity{
				Address:   signer.Hex(),
				Nonce:     proof.Nonce,
				ExpiresAt: expiresAt,
			}, identity)
		})
	})
}
