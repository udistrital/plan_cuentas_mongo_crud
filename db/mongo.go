package db

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/astaxie/beego"
	"github.com/astaxie/beego/logs"
	"github.com/globalsign/mgo"
	"github.com/udistrital/utils_oas/ssm"
)

// configOrEnv reads a value from beego config and falls back to an environment
// variable when the config key is empty (e.g. during tests where app.conf is
// not loaded).
func configOrEnv(beegoKey, envKey string) string {
	v := beego.AppConfig.String(beegoKey)
	if v != "" {
		return v
	}
	return os.Getenv(envKey)
}

// Cursor devuelve un apuntador con la conexión a la bd y la colección especifica
func Cursor(session *mgo.Session, Collection string) *mgo.Collection {
	mongoDB := configOrEnv("mongo::db", "PLAN_CUENTAS_MONGO_CRUD__DB_NAME")
	return session.DB(mongoDB).C(Collection)
}

// GetSession crea una sesión con las credenciales
func GetSession() (*mgo.Session, error) {
	username, password, err := getMongoCredentials()
	if err != nil {
		return nil, err
	}

	host := configOrEnv("mongo::host", "PLAN_CUENTAS_MONGO_CRUD__DB_URL")
	port := configOrEnv("mongo::port", "PLAN_CUENTAS_MONGO_CRUD__DB_PORT")
	db := configOrEnv("mongo::db", "PLAN_CUENTAS_MONGO_CRUD__DB_NAME")
	auth := configOrEnv("mongo::auth", "PLAN_CUENTAS_MONGO_CRUD__DB_AUTH")

	info := &mgo.DialInfo{
		Addrs:    []string{host + ":" + port},
		Timeout:  60 * time.Second,
		Database: db,
		Username: username,
		Password: password,
		Source:   auth,
	}

	session, err := mgo.DialWithInfo(info)
	if err != nil {
		return nil, err
	}
	session.SetMode(mgo.Monotonic, true)
	return session, nil
}

func getMongoCredentials() (string, string, error) {
	baseParameterStore := configOrEnv("parameterStore", "PARAMETER_STORE")
	if baseParameterStore == "" {
		logs.Info("usando credenciales locales para la conexión a MongoDB")
		user := configOrEnv("mongo::user", "PLAN_CUENTAS_MONGO_CRUD__DB_USER")
		pass := configOrEnv("mongo::pass", "PLAN_CUENTAS_MONGO_CRUD__DB_PASS")
		return user, pass, nil
	}

	appname := beego.AppConfig.String("appname")
	parameterBasePath := fmt.Sprintf("/%s/%s/db/", baseParameterStore, appname)

	ctx := context.Background()

	username, err := ssm.GetValueFromParameterStore(ctx, parameterBasePath+"username")
	if err != nil {
		logs.Critical("error consultando username: %v", err)
		return "", "", errors.New("error consultando credenciales: " + err.Error())
	}

	password, err := ssm.GetValueFromParameterStore(ctx, parameterBasePath+"password")
	if err != nil {
		logs.Critical("error consultando password: %v", err)
		return "", "", errors.New("error consultando credenciales: " + err.Error())
	}

	return username, password, nil
}
