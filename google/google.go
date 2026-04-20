package google

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"os"
	"strings"

	"github.com/yourorg/common-configs/config"
	"github.com/yourorg/common-configs/constant/integer"
	"github.com/yourorg/common-configs/constant/str"
	"github.com/yourorg/common-configs/constant/sym"
	"github.com/yourorg/common-configs/google/cloud/oauth"
	"github.com/yourorg/common-configs/google/cloud/pubsub/publisher"
	"github.com/yourorg/common-configs/google/cloud/scheduler"
	"github.com/yourorg/common-configs/google/cloud/storage"
	"github.com/yourorg/common-configs/google/drive"
	"github.com/yourorg/common-configs/google/firebase"
	"github.com/yourorg/common-configs/log"
	"github.com/yourorg/common-configs/response"
	"cloud.google.com/go/pubsub"
	secretmanager "cloud.google.com/go/secretmanager/apiv1"
	"golang.org/x/oauth2/google"
)

const (
	googleAppCredEnvVar = "GOOGLE_APPLICATION_CREDENTIALS" //nolint:gosec // This is an env var name, not a credential
)

var (
	errFailedToDecodeGoogleJsonKey            = "failed to decode google json key"
	errFailedToUnmarshalJsonKey               = "failed to unmarshal json key to its struct"
	errFailedToGetGoogleCredentialFromJsonKey = "failed to get google credential from json key"
	errMissingGoogleConfiguration             = "missing google configuration"

	Manager IManager
)

func CreateCredentials(ctx context.Context, config config.Config) (credentials *google.Credentials, jsonKey *JsonKey) {
	cfg := config.GetObject().Google

	if cfg == nil || cfg.Disabled {
		log.Warn(ctx, "Google manager is disabled")
		return
	}

	validateCfg(ctx, cfg)

	var b []byte
	var err error
	if _, exists := os.LookupEnv(googleAppCredEnvVar); !exists {
		// Check if key is json in base64 or not
		if strings.HasPrefix(cfg.Credential, sym.OpenCurlyBracket) &&
			strings.HasSuffix(cfg.Credential, sym.CloseCurlyBracket) {
			b = []byte(cfg.Credential)
		} else {
			b, err = base64.StdEncoding.DecodeString(cfg.Credential)
		}
		if err != nil {
			log.Fatal(ctx, err, errFailedToDecodeGoogleJsonKey)
			return
		}

		// unmarshall to struct for future usage
		jsonKey = &JsonKey{}
		err = json.Unmarshal(b, jsonKey)
		if err != nil {
			log.Fatalf(ctx, err, errFailedToUnmarshalJsonKey)
			return
		}
	}

	// Get google credentials
	if b != nil && len(b) > integer.Zero {
		credentials, err = google.CredentialsFromJSON(ctx, b, secretmanager.DefaultAuthScopes()...)
	} else {
		credentials, err = google.FindDefaultCredentials(ctx, secretmanager.DefaultAuthScopes()...)
	}
	if err != nil {
		log.Fatal(ctx, err, errFailedToGetGoogleCredentialFromJsonKey)
		return
	}

	log.Info(ctx, "Google credentials is initiated")
	return
}

func validateCfg(ctx context.Context, cfg *config.GoogleConfig) {
	// If credential not found return error
	if cfg.Credential == str.Empty {
		log.Fatal(ctx, response.InitFailed, errMissingGoogleConfiguration)
		return
	}
}

func Init(
	ctx context.Context,
	credentials *google.Credentials,
	jsonKey *JsonKey,
	firebaseApp firebase.App,
	oauthClient oauth.Client,
	pubsubClient *pubsub.Client,
	schedulerService scheduler.IService,
	storageClient storage.IClient,
	driveService drive.IService,
) {
	Manager = &managerImpl{
		credentials:      credentials,
		jsonKey:          jsonKey,
		firebaseApp:      firebaseApp,
		oauthClient:      oauthClient,
		pubsubClient:     pubsubClient,
		schedulerService: schedulerService,
		storageClient:    storageClient,
		driveService:     driveService,
	}
	log.Info(ctx, "Google manager is initiated")
}

func (m *managerImpl) GetJsonKey() *JsonKey {
	return m.jsonKey
}

func (m *managerImpl) GetCredentials() *google.Credentials {
	return m.credentials
}

func (m *managerImpl) GetFirebaseApp() firebase.App {
	return m.firebaseApp
}

func (m *managerImpl) GetOAuthClient() oauth.Client {
	return m.oauthClient
}

func (m *managerImpl) GetPubSubClient() *pubsub.Client {
	return m.pubsubClient
}

func (m *managerImpl) NewPubSubPublisher(topicId string, opts ...publisher.TopicOption) publisher.Publisher {
	return publisher.NewPublisher(m.pubsubClient, topicId, opts...)
}

func (m *managerImpl) GetSchedulerService() scheduler.IService {
	return m.schedulerService
}

func (m *managerImpl) GetStorageClient() storage.IClient {
	return m.storageClient
}

func (m *managerImpl) GetDriveService() drive.IService {
	return m.driveService
}
