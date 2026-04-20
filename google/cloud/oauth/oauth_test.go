package oauth

import (
	"github.com/yourorg/common-configs/config"
	"github.com/yourorg/common-configs/log"
	mocksConfig "github.com/yourorg/common-configs/mocks/config"
	mocksLog "github.com/yourorg/common-configs/mocks/log"
	mocksRestClient "github.com/yourorg/common-configs/mocks/transport/restclient"
	"github.com/yourorg/common-configs/transport/restclient"
	"context"
	"github.com/go-resty/resty/v2"
	"github.com/jarcoal/httpmock"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"testing"
)

var (
	ctx         context.Context
	oriLog      log.Logger
	mockLog     *mocksLog.MockLogger
	mockConfig  *mocksConfig.MockConfig
	oriManager  restclient.IManager
	mockManager *mocksRestClient.MockIManager
	client      *restclient.Client
)

type OAuthTestSuite struct {
	suite.Suite
}

func (s *OAuthTestSuite) SetupSuite() {
	oriLog = log.GetLogger()
	oriManager = restclient.Manager
}

func (s *OAuthTestSuite) TearDownSuite() {
	log.SetLogger(oriLog)
	restclient.Manager = oriManager
}

func (s *OAuthTestSuite) SetupTest() {
	// Replace logger with mock
	mockLog = &mocksLog.MockLogger{}
	log.SetLogger(mockLog)

	// Init all object
	ctx = context.Background()
	mockConfig = &mocksConfig.MockConfig{}
	mockConfig.On("GetObject").Return(
		&config.Object{
			Transport: &config.TransportConfig{
				Client: &config.ClientConfig{
					Rest: &config.RestClientConfig{
						Insecure: false,
					},
				},
			},
		},
	)

	// Replace manager with mock
	mockManager = &mocksRestClient.MockIManager{}
	restclient.Manager = mockManager

	// Replace default client with mock
	client = &restclient.Client{Resty: resty.New()}
	mockManager.On("GetDefaultClient").Return(client)

	// block all HTTP requests
	httpmock.ActivateNonDefault(client.Resty.GetClient())
}

func (s *OAuthTestSuite) TearDownTest() {
}

func TestOAuthTestSuite(t *testing.T) {
	suite.Run(t, new(OAuthTestSuite))
}

func (s *OAuthTestSuite) TestVerifyTokenHttpGetError() {
	oauthClient := &clientImpl{tokeninfoEndpoint: "test"}
	mockLog.EXPECT().Error(mock.Anything, mock.Anything, errFailedToGetTokenInfo)
	_, _ = oauthClient.VerifyToken(ctx, "token")
}
