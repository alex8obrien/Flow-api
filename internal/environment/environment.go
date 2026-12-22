package environment

import (
	"fmt"
	"os"

	"github.com/alex8obrien/flow/internal/util"

	"github.com/joho/godotenv"
)

const (
	Address          = "ADDRESS"
	CertFile         = "CERT_FILE"
	KeyFile          = "KEY_FILE"
	AllowOrigins     = "ALLOW_ORIGIN"
	Dsn              = "POSTGRES_DSN"
	ApplicationName  = "APPLICATION_NAME"
	JwtIssuerURL     = "JWT_ISSUER_URL"
	JwksURL          = "JWKS_URL"
	JwtSigningMethod = "JWT_SIGNING_METHOD"
	JwtAudience      = "JWT_AUDIENCE"
	OtlpEndpoint     = "OTLP_ENDPOINT"
)

const errMessage = "missing environment variable %s"

// InitEnv loads environment file at the specified path.
// Confirms that every required variable has a set value.
func InitEnv(path string) error {
	if err := godotenv.Overload(path); err != nil {
		return fmt.Errorf("failed to load environment file. path: %s. error: %w", path, err)
	}

	if GetEnv(Address) == "" {
		return fmt.Errorf(errMessage, Address)
	}
	if GetEnv(CertFile) == "" {
		return fmt.Errorf(errMessage, CertFile)
	}
	if GetEnv(KeyFile) == "" {
		return fmt.Errorf(errMessage, KeyFile)
	}
	if GetEnv(AllowOrigins) == "" {
		return fmt.Errorf(errMessage, AllowOrigins)
	}
	if GetEnv(Dsn) == "" {
		return fmt.Errorf(errMessage, Dsn)
	}
	if GetEnv(ApplicationName) == "" {
		return fmt.Errorf(errMessage, ApplicationName)
	}
	if GetEnv(JwtIssuerURL) == "" {
		return fmt.Errorf(errMessage, JwtIssuerURL)
	}
	if GetEnv(JwksURL) == "" {
		return fmt.Errorf(errMessage, JwksURL)
	}
	if GetEnv(JwtSigningMethod) == "" {
		return fmt.Errorf(errMessage, JwtSigningMethod)
	}
	if GetEnv(JwtAudience) == "" {
		return fmt.Errorf(errMessage, JwtAudience)
	}
	if GetEnv(OtlpEndpoint) == "" {
		return fmt.Errorf(errMessage, OtlpEndpoint)
	}

	for _, key := range []string{JwtIssuerURL, JwksURL, JwtAudience} {
		if err := util.ValidateHTTPSURL(GetEnv(key)); err != nil {
			return fmt.Errorf("invalid environment variable %s: %w", key, err)
		}
	}

	return nil
}

func GetEnv(key string) string {
	return os.Getenv(key)
}
