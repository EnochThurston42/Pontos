package capability

import("context";"encoding/json";"errors";"fmt";"sort";"strings";"sync";"time")
type Handler func(context.Context,[]byte)([]byte,error)
type Spec struct{Name,Description,Version string;Timeout time.Duration;Enabled bool;Permissions []string;InputSchema json.RawMessage;Run Handler}
type Registry struct{mu sync.RWMutex;items map[string]Spec;permissions map[string]bool}
func New()*Registry{return &Registry{items:map[string]Spec{},permissions:map[string]bool{}}}
func(r *Registry)Register(s Spec)error{
	s.Name=strings.TrimSpace(s.Name);if s.Name==""||s.Run==nil{return errors.New("capability requires name and handler")}
	if s.Timeout<=0{s.Timeout=5*time.Second};if s.Timeout>time.Minute{return errors.New("capability timeout exceeds one minute")}
	if len(s.InputSchema)==0{s.InputSchema=json.RawMessage(`{"type":"object"}`)};if !json.Valid(s.InputSchema){return errors.New("capability input schema must be valid JSON")};s.InputSchema=append(json.RawMessage(nil),s.InputSchema...)
	r.mu.Lock();defer r.mu.Unlock();if _,ok:=r.items[s.Name];ok{return fmt.Errorf("capability %q already registered",s.Name)}
	s.Permissions=append([]string(nil),s.Permissions...);r.items[s.Name]=s;return nil
}
func(r *Registry)SetPermission(name string,allowed bool)error{name=strings.TrimSpace(name);if name==""{return errors.New("permission name is empty")};r.mu.Lock();defer r.mu.Unlock();r.permissions[name]=allowed;return nil}
func(r *Registry)SetEnabled(name string,enabled bool)error{r.mu.Lock();defer r.mu.Unlock();s,ok:=r.items[name];if !ok{return fmt.Errorf("unknown capability %q",name)};s.Enabled=enabled;r.items[name]=s;return nil}
func(r *Registry)List()[]Spec{r.mu.RLock();defer r.mu.RUnlock();out:=make([]Spec,0,len(r.items));for _,s:=range r.items{s.Run=nil;s.Permissions=append([]string(nil),s.Permissions...);s.InputSchema=append(json.RawMessage(nil),s.InputSchema...);out=append(out,s)};sort.Slice(out,func(i,j int)bool{return out[i].Name<out[j].Name});return out}
func(r *Registry)Execute(ctx context.Context,name string,input []byte)([]byte,error){
	r.mu.RLock();s,ok:=r.items[name];if !ok{r.mu.RUnlock();return nil,fmt.Errorf("unknown capability %q",name)};if !s.Enabled{r.mu.RUnlock();return nil,fmt.Errorf("capability %q is disabled",name)};for _,permission:=range s.Permissions{if !r.permissions[permission]{r.mu.RUnlock();return nil,fmt.Errorf("capability %q requires permission %q",name,permission)}};r.mu.RUnlock()
	ctx,cancel:=context.WithTimeout(ctx,s.Timeout);defer cancel();out:=make(chan result,1)
	go func(){b,e:=s.Run(ctx,input);out<-result{b,e}}()
	select{case <-ctx.Done():return nil,ctx.Err();case x:=<-out:if x.err!=nil{return nil,x.err};if len(x.data)>1<<20{return nil,errors.New("capability output exceeds 1 MiB")};return x.data,nil}
}
type result struct{data []byte;err error}
