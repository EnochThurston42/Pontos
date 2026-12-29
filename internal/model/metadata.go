package model

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

type MetadataSource string

const (
	SourceDeployment MetadataSource = "deployment"
	SourceCatalog MetadataSource = "catalog"
	SourceUserOverride MetadataSource = "user-override"
	SourceEstimated MetadataSource = "estimated"
)

type MetadataRecord struct {
	Info ModelInfo
	Source MetadataSource
	ObservedAt time.Time
	Confidence float64
}

type Catalog struct {
	mu sync.RWMutex
	deployments map[string]MetadataRecord
	entries map[string]MetadataRecord
	overrides map[string]MetadataRecord
}

func NewCatalog() *Catalog {
	return &Catalog{deployments:map[string]MetadataRecord{},entries:map[string]MetadataRecord{},overrides:map[string]MetadataRecord{}}
}

func metadataKey(provider, modelID string) string {
	return strings.ToLower(strings.TrimSpace(provider)) + "/" + strings.ToLower(strings.TrimSpace(modelID))
}

func validateRecord(provider, modelID string, record MetadataRecord) error {
	if strings.TrimSpace(provider)=="" || strings.TrimSpace(modelID)=="" { return errors.New("provider and model ID are required") }
	if record.Info.InputLimit<=0 { return errors.New("input context limit must be positive") }
	if record.Info.OutputLimit<0 || record.Info.CombinedLimit<0 { return errors.New("token limits cannot be negative") }
	if record.Confidence<0 || record.Confidence>1 { return errors.New("metadata confidence must be between 0 and 1") }
	return nil
}

func (c *Catalog) SetDeployment(provider, modelID string, record MetadataRecord) error {
	return c.set(c.deployments,provider,modelID,record,SourceDeployment)
}
func (c *Catalog) SetCatalog(provider, modelID string, record MetadataRecord) error {
	return c.set(c.entries,provider,modelID,record,SourceCatalog)
}
func (c *Catalog) SetUserOverride(provider, modelID string, record MetadataRecord) error {
	return c.set(c.overrides,provider,modelID,record,SourceUserOverride)
}
func (c *Catalog) set(target map[string]MetadataRecord,provider,modelID string,record MetadataRecord,source MetadataSource)error{
	if err:=validateRecord(provider,modelID,record);err!=nil{return err}
	record.Source=source
	record.Info.Provider=provider
	record.Info.ID=modelID
	record.Info.MetadataSource=string(source)
	record.Info.MetadataKnown=true
	if record.ObservedAt.IsZero(){record.ObservedAt=time.Now().UTC()}
	c.mu.Lock();defer c.mu.Unlock();target[metadataKey(provider,modelID)]=record
	return nil
}

// Resolve prefers actual deployment metadata, then the maintained catalog,
// then a user-confirmed override. Unknown models receive an explicitly marked
// conservative estimate; model names are never used to guess context length.
func (c *Catalog) Resolve(provider, modelID string, fallbackInput, fallbackOutput int) (MetadataRecord,error) {
	if strings.TrimSpace(provider)==""||strings.TrimSpace(modelID)==""{return MetadataRecord{},errors.New("provider and model ID are required")}
	key:=metadataKey(provider,modelID)
	c.mu.RLock()
	for _,source:=range []map[string]MetadataRecord{c.deployments,c.entries,c.overrides}{
		if record,ok:=source[key];ok{c.mu.RUnlock();return record,nil}
	}
	c.mu.RUnlock()
	if fallbackInput<=0{return MetadataRecord{},fmt.Errorf("no context metadata for %s/%s and no conservative fallback configured",provider,modelID)}
	return MetadataRecord{
		Info:ModelInfo{ID:modelID,Provider:provider,InputLimit:fallbackInput,OutputLimit:fallbackOutput,MetadataSource:string(SourceEstimated),MetadataKnown:false},
		Source:SourceEstimated,Confidence:0.25,
	},nil
}
