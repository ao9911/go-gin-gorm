package mongo

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"io/ioutil"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readconcern"
	"go.mongodb.org/mongo-driver/mongo/readpref"
	"go.mongodb.org/mongo-driver/mongo/writeconcern"
)

type Config struct {
	Addrs            []string
	Username         string
	Password         string
	MaxPool          uint64
	ReplicaSet       string
	CAFilePath       string
	PrimaryPreferred bool
	RetryWrites      bool
	ConnTimeout      time.Duration
	MaxIdletime      time.Duration
	SocketTimeout    time.Duration
}

func NewMongo(c *Config) (client *mongo.Client) {
	var err error
	clientOptions := options.Client()
	if c.Username != "" && c.Password != "" {
		clientOptions.SetAuth(options.Credential{Username: c.Username, Password: c.Password})
	}
	if c.ReplicaSet != "" {
		clientOptions.SetReplicaSet(c.ReplicaSet)
	}
	clientOptions.SetHosts(c.Addrs)
	clientOptions.SetConnectTimeout(time.Duration(c.ConnTimeout))
	clientOptions.SetMaxPoolSize(c.MaxPool)
	clientOptions.SetCompressors([]string{"zstd"}).SetZstdLevel(3)
	clientOptions.SetMaxConnIdleTime(time.Duration(c.MaxIdletime))
	clientOptions.SetSocketTimeout(time.Duration(c.SocketTimeout))
	clientOptions.SetHeartbeatInterval(time.Second)
	clientOptions.SetReadPreference(readpref.SecondaryPreferred())
	clientOptions.SetRetryWrites(c.RetryWrites)
	if c.PrimaryPreferred {
		clientOptions.SetReadPreference(readpref.PrimaryPreferred())
	}
	clientOptions.SetReadConcern(readconcern.Local())
	clientOptions.SetWriteConcern(writeconcern.New(writeconcern.W(1), writeconcern.J(true)))
	if c.CAFilePath != "" {
		tlsConfig, err := getCustomTLSConfig(c.CAFilePath)
		if err != nil {
			log.Fatalf("Failed getting TLS configuration: %v", err)
		}
		clientOptions.SetTLSConfig(tlsConfig)
	}
	client, err = mongo.Connect(context.TODO(), clientOptions)
	if err != nil {
		log.Fatalf("mongo.Connect error %v", err)
		return
	}
	err = client.Ping(context.TODO(), nil)
	if err != nil {
		log.Fatalf("client.Ping error %v", err)
	}
	return
}

func getCustomTLSConfig(caFile string) (*tls.Config, error) {
	tlsConfig := new(tls.Config)
	certs, err := ioutil.ReadFile(caFile)

	if err != nil {
		return tlsConfig, err
	}

	tlsConfig.RootCAs = x509.NewCertPool()
	ok := tlsConfig.RootCAs.AppendCertsFromPEM(certs)

	if !ok {
		return tlsConfig, errors.New("failed parsing pem file")
	}

	return tlsConfig, nil
}
