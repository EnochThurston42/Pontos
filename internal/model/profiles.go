package model

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Profile struct {
	Provider string `json:"provider"`
	Model string `json:"model"`
	InputLimit int `json:"input_limit"`
	OutputLimit int `json:"output_limit,omitempty"`
	CombinedLimit int `json:"combined_limit,omitempty"`
	WorkingBudget int `json:"working_budget,omitempty"`
	MetadataSource string `json:"metadata_source"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ProfileStore struct { Path string }

func (s ProfileStore) Load() ([]Profile,error) {
	if strings.TrimSpace(s.Path)=="" { return nil,errors.New("profile path is empty") }
	data,err:=os.ReadFile(s.Path)
	if errors.Is(err,os.ErrNotExist) { return nil,nil }
	if err!=nil { return nil,err }
	var profiles []Profile
	if err:=json.Unmarshal(data,&profiles);err!=nil{return nil,err}
	return profiles,nil
}

func (s ProfileStore) Get(provider,modelID string)(Profile,bool,error){
	profiles,err:=s.Load();if err!=nil{return Profile{},false,err}
	for _,p:=range profiles{
		if strings.EqualFold(p.Provider,provider)&&strings.EqualFold(p.Model,modelID){return p,true,nil}
	}
	return Profile{},false,nil
}

func (s ProfileStore) Put(profile Profile)error{
	if strings.TrimSpace(s.Path)==""{return errors.New("profile path is empty")}
	profile.Provider=strings.TrimSpace(profile.Provider);profile.Model=strings.TrimSpace(profile.Model)
	if profile.Provider==""||profile.Model==""{return errors.New("provider and model are required")}
	if profile.InputLimit<=0{return errors.New("input limit must be positive")}
	if profile.OutputLimit<0||profile.CombinedLimit<0||profile.WorkingBudget<0{return errors.New("token limits cannot be negative")}
	if profile.MetadataSource==""{profile.MetadataSource=string(SourceUserOverride)}
	profile.UpdatedAt=time.Now().UTC()
	profiles,err:=s.Load();if err!=nil{return err}
	replaced:=false
	for i:=range profiles{
		if strings.EqualFold(profiles[i].Provider,profile.Provider)&&strings.EqualFold(profiles[i].Model,profile.Model){
			profiles[i]=profile;replaced=true;break
		}
	}
	if !replaced{profiles=append(profiles,profile)}
	data,err:=json.MarshalIndent(profiles,"","  ");if err!=nil{return err}
	if err:=os.MkdirAll(filepath.Dir(s.Path),0700);err!=nil{return err}
	tmp,err:=os.CreateTemp(filepath.Dir(s.Path),".profiles-*.tmp");if err!=nil{return err}
	tmpName:=tmp.Name()
	defer os.Remove(tmpName)
	if err:=tmp.Chmod(0600);err!=nil{tmp.Close();return err}
	if _,err:=tmp.Write(data);err!=nil{tmp.Close();return err}
	if err:=tmp.Sync();err!=nil{tmp.Close();return err}
	if err:=tmp.Close();err!=nil{return err}
	if err:=os.Rename(tmpName,s.Path);err!=nil{return err}
	return nil
}
