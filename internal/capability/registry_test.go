package capability
import("context";"testing";"time")
func TestExplicitEnableAndExecute(t *testing.T){r:=New();if err:=r.Register(Spec{Name:"echo",Enabled:false,Timeout:time.Second,Run:func(_ context.Context,b []byte)([]byte,error){return b,nil}});err!=nil{t.Fatal(err)}
if _,err:=r.Execute(context.Background(),"echo",[]byte("x"));err==nil{t.Fatal("disabled capability ran")}
if err:=r.SetEnabled("echo",true);err!=nil{t.Fatal(err)};got,err:=r.Execute(context.Background(),"echo",[]byte("ok"));if err!=nil||string(got)!="ok"{t.Fatalf("%q %v",got,err)}}
func TestRejectDuplicate(t *testing.T){r:=New();s:=Spec{Name:"x",Run:func(context.Context,[]byte)([]byte,error){return nil,nil}};if err:=r.Register(s);err!=nil{t.Fatal(err)};if err:=r.Register(s);err==nil{t.Fatal("expected duplicate error")}}

func TestPermissionsMustBeGranted(t *testing.T) {
	r:=New()
	if err:=r.Register(Spec{Name:"read",Enabled:true,Permissions:[]string{"memory:read"},Run:func(context.Context,[]byte)([]byte,error){return []byte("ok"),nil}});err!=nil{t.Fatal(err)}
	if _,err:=r.Execute(context.Background(),"read",nil);err==nil{t.Fatal("expected permission denial")}
	if err:=r.SetPermission("memory:read",true);err!=nil{t.Fatal(err)}
	if _,err:=r.Execute(context.Background(),"read",nil);err!=nil{t.Fatal(err)}
	if err:=r.SetPermission("memory:read",false);err!=nil{t.Fatal(err)}
	if _,err:=r.Execute(context.Background(),"read",nil);err==nil{t.Fatal("expected revoked permission denial")}
}
