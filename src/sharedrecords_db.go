package main

import (
	"errors"
	"strings"
	"time"

	uuid "github.com/hashicorp/go-uuid"
	"github.com/securitybunker/databunker/src/storage"
	"github.com/securitybunker/databunker/src/utils"
	"go.mongodb.org/mongo-driver/bson"
)

func (dbobj dbcon) saveSharedRecord(userTOKEN string, fields string, endtime int32, appName string, partner string, conf Config) (string, error) {
	if utils.CheckValidUUID(userTOKEN) == false {
		return "", errors.New("Bad UUID")
	}
	if len(appName) > 0 {
		apps, _ := dbobj.listAllApps(conf)
		if strings.Contains(string(apps), appName) == false {
			return "", errors.New("The app name was not found")
		}
	}
	recordUUID, err := uuid.GenerateUUID()
	if err != nil {
		return "", err
	}
	now := int32(time.Now().Unix())
	bdoc := bson.M{}
	bdoc["token"] = userTOKEN
	bdoc["record"] = recordUUID
	bdoc["when"] = now
	bdoc["endtime"] = endtime
	if len(fields) > 0 {
		bdoc["fields"] = fields
	}
	if len(appName) > 0 {
		bdoc["app"] = appName
	}
	if len(partner) > 0 {
		bdoc["partner"] = partner
	}
	_, err = dbobj.store.CreateRecord(storage.TblName.Sharedrecords, &bdoc)
	if err != nil {
		return "", err
	}
	return recordUUID, nil
}

func (dbobj dbcon) getSharedRecord(recordUUID string) (checkRecordResult, error) {
	var result checkRecordResult
	//if utils.CheckValidUUID(recordUUID) == false {
	//	return result, errors.New("Failed to authenticate")
	//}
	record, err := dbobj.store.GetRecord(storage.TblName.Sharedrecords, "record", recordUUID)
	if record == nil || err != nil {
		return result, errors.New("Failed to authenticate")
	}
	result.name = recordUUID
	// tokenType = temp
	now := int32(time.Now().Unix())
	if now > record["endtime"].(int32) {
		return result, errors.New("The shared record has expired")
	}
	result.token = utils.GetUuidString(record["token"])
	if value, ok := record["fields"]; ok {
		result.fields = value.(string)
	}
	// session shares are no longer supported; old ones must not fall back to the profile
	if len(utils.GetStringValue(record["session"])) > 0 {
		return result, errors.New("Session shares are not supported")
	}
	if value, ok := record["app"]; ok {
		result.appName = value.(string)
	}
	return result, nil
}
