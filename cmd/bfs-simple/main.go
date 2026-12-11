package main
import (
  "bytes"; "errors"; "flag"; "fmt"; "io"; "io/ioutil"; "log"; "net/http"; "net/http/cookiejar"; "os"; "os/exec"; "runtime"; "strconv"; "strings"; "time"
  "github.com/alimsk/shopee"; jsoniter "github.com/json-iterator/go"
)
var version string
var ( delay=flag.Duration("d",0,"delay sebelum request persiapan checkout"); subFSTime=flag.Duration("sub",0,"kurangi waktu flash sale"); cookieFile=flag.String("f","cookie","cookie file") )
func fixTimezone() { out,err:=exec.Command("/system/bin/getprop","persist.sys.timezone").Output(); if err!=nil{return}; z,err:=time.LoadLocation(strings.TrimSpace(string(out))); if err!=nil{return}; time.Local=z }
func init(){ if runtime.GOOS=="android" { fixTimezone() } }
func cookiesToString(cookies []*http.Cookie) []byte { r,_:=http.NewRequest("","",nil); for _,cookie:=range cookies { r.AddCookie(cookie) }; return []byte(r.Header.Get("Cookie")) }
func main(){
  flag.Parse(); log.SetFlags(0)
  if flag.NArg()>0 { switch flag.Arg(0) { case "info": itemInfo(); case "version": fmt.Println(version,"github.com/alimsk/bfs"); default: log.Fatal("unknown subcommand: ",flag.Arg(0)) }; return }
  f,err:=os.Open(*cookieFile); fatalIf(err); b,err:=io.ReadAll(f); fatalfIf("error reading stdin: %v",err); b=bytes.TrimSpace(b); f.Close()
  log.Println("attempting to parse cookie json"); c,err:=loginFromCookieJson(b); if err!=nil { log.Println("error:",err); log.Println("parsing cookie string"); c,err=shopee.NewFromCookieString(string(b)); fatalIf(err) }
  acc,err:=c.FetchAccountInfo(); fatalIf(err); defer func(){ _=ioutil.WriteFile(*cookieFile,cookiesToString(c.Client.GetClient().Jar.Cookies(shopee.ShopeeUrl)),0600) }(); fmt.Println("login sebagai",acc.Username())
  addrs,err:=c.FetchAddresses(); fatalIf(err); _,addr:=addrs.DeliveryAddress(); if addr==(shopee.AddressInfo{}) { log.Fatal("alamat utama tidak disetting, silahkan setting terlebih dahulu") }
  urlstr:=input("URL: "); item,err:=c.FetchItemFromURL(urlstr); fatalIf(err); fmt.Println(item.Name())
  fmt.Println("\nPilih Model"); for i,m:=range item.Models(){ fmt.Println(); fmt.Println(i,m.Name()); fmt.Println("id:",m.ModelID()); fmt.Println("stok:",m.Stock()); fmt.Println("harga:",formatPrice(m.Price())); fmt.Println("flashsale mendatang:",m.HasUpcomingFsale()) }; fmt.Println(); model:=item.Models()[inputint("Pilih: ")]
  fmt.Println("\nMetode Pembayaran"); channels:=[...]shopee.PaymentChannel{shopee.ShopeePay,shopee.COD,shopee.TransferBank,shopee.Alfamart,shopee.Indomaret}; for i,ch:=range channels { fmt.Println(i,ch.Name()) }; fmt.Println(); payment:=channels[inputint("Pilih: ")]; paymentOption:=""; if len(payment.Options())>0 { for i,ch:=range payment.Options(){fmt.Println(i,ch.Name)}; fmt.Println(); paymentOption=payment.Options()[inputint("Pilih:")].OptionInfo }
  fmt.Println("\nmengambil info logistik"); logistics,err:=c.FetchShippingInfo(addr,item); fatalIf(err); usable:=logistics[:0]; for _,l:=range logistics { if !l.HasWarning(){usable=append(usable,l)} }; logistics=usable; if len(logistics)==0 { log.Fatal("tidak ada channel logistik yang tersedia") }
  fmt.Println("\nChannel Logistik"); for i,l:=range logistics { fmt.Println(i,l.Name(),"|",formatPrice(l.PriceBeforeDiscount())) }; fmt.Println(); logistic:=logistics[inputint("Pilih: ")]
  log.SetFlags(log.Ltime|log.Lmicroseconds); fsale:=time.Unix(item.UpcomingFsaleStartTime(),0); citem:=shopee.ChooseModel(item,model.ModelID())
  if fsale.After(time.Now()){ log.Println("flash sale pada",fsale.Format("3:04:05 PM")); wait:=time.Until(fsale)-*subFSTime; if wait>0 {time.Sleep(wait)}; log.Println("refresh item"); item,err=c.FetchItem(item.ShopID(),item.ItemID()); fatalIf(err); citem=shopee.ChooseModel(item,model.ModelID()) }
  prepareCheckout(c,citem,shopee.CheckoutParams{Addr:addr,Item:citem,Payment:payment,PaymentOption:paymentOption,Logistic:logistic})
}
func prepareCheckout(c shopee.Client,citem shopee.CheckoutableItem,params shopee.CheckoutParams){ log.Println("start validasi checkout"); fatalIf(c.ValidateCheckout(citem)); log.Println("validasi selesai"); if *delay>0 {time.Sleep(*delay)}; log.Println("start persiapan checkout"); _,err:=c.CheckoutGetQuick(params.WithTimestamp(time.Now().Unix())); fatalIf(err); log.Println("persiapan checkout selesai"); log.Println("STOP: belum ada pesanan yang dikirim."); log.Println("Periksa ulang detail di Shopee dan konfirmasi sendiri hanya jika semuanya benar.") }
func itemInfo(){
  urlstr:=flag.Arg(1); c,err:=shopee.NewFromCookieString("csrftoken="+randstr(32)); fatalIf(err); item,err:=c.FetchItemFromURL(urlstr); fatalIf(err)
  fs:="tidak ada"; if item.IsFlashSale(){fs="sedang berlangsung"} else if item.HasUpcomingFsale(){fs="pada jam "+time.Unix(item.UpcomingFsaleStartTime(),0).Format("3:04:05 PM")}
  fields:=[...]struct{key string; value interface{}}{{"Flashsale",fs},{"Harga",formatPrice(item.Price())},{"Stok",item.Stock()},{"Kategori",strings.Join(item.CatNames(),", ")},{"Shopid",item.ShopID()},{"Itemid",item.ItemID()}}; longest:=0; for _,v:=range fields {if len(v.key)>longest {longest=len(v.key)}}; fmt.Println(item.Name()); fmt.Println(); for _,v:=range fields {fmt.Printf("%-*s %v\n",longest+1,v.key+":",v.value)}
  for _,m:=range item.Models(){fmt.Println("\n"+m.Name(),"\nID:                 ",m.ModelID(),"\nHarga:              ",formatPrice(m.Price()),"\nStok:               ",m.Stock(),"\nFlashsale Mendatang:",ternary(m.HasUpcomingFsale(),"Ya","Tidak"))}
}
func loginFromCookieJson(b []byte)(shopee.Client,error){
  if !jsoniter.Valid(b){return shopee.Client{},errors.New("not a valid json input")}; json:=jsoniter.Get(b); cookies:=make([]*http.Cookie,json.Size())
  for i:=0;i<json.Size();i++ { item:=json.Get(i); value,err:=strconv.Unquote(item.Get("value").ToString()); if err!=nil {value=item.Get("value").ToString()}; cookies[i]=&http.Cookie{Name:item.Get("name").ToString(),Value:value,Domain:item.Get("domain").ToString(),HttpOnly:item.Get("httpOnly").ToBool(),Path:item.Get("path").ToString(),Secure:item.Get("secure").ToBool()} }
  jar,_:=cookiejar.New(nil); jar.SetCookies(shopee.ShopeeUrl,cookies); return shopee.New(jar)
}
func fatalIf(err error){if err!=nil{log.Fatal(err)}}
func fatalfIf(format string,err error){if err!=nil{log.Fatalf(format,err)}}
