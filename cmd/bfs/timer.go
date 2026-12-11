package main

import (
  "fmt"
  "strings"
  "time"

  "github.com/alimsk/shopee"
  tea "github.com/charmbracelet/bubbletea"
)

type TaskStatus int
const ( statusPending TaskStatus = iota; statusRunning; statusDone )
type Task struct { title string; err error; status TaskStatus; duration time.Duration }
type TimerModel struct {
  c shopee.Client; item shopee.CheckoutableItem; payment shopee.PaymentChannel; paymentOption string
  addr shopee.AddressInfo; logistic shopee.LogisticChannelInfo; fsale time.Time
  countdownCmd tea.Cmd; countdownView string; msgch chan tea.Msg; err error
  tasks []Task; currentTask int; currentTaskStart time.Time; spent time.Duration; win tea.WindowSizeMsg
}
func NewTimerModel(c shopee.Client, item shopee.CheckoutableItem, payment shopee.PaymentChannel, paymentOption string, addr shopee.AddressInfo, logistic shopee.LogisticChannelInfo) *TimerModel {
  fsale := time.Unix(item.UpcomingFsaleStartTime(), 0)
  return &TimerModel{c:c,item:item,payment:payment,paymentOption:paymentOption,addr:addr,logistic:logistic,fsale:fsale,countdownCmd:ternary(item.HasUpcomingFsale(),countdown(fsale),nil),countdownView:ternary(item.HasUpcomingFsale(),countdownFormat(fsale.Sub(time.Now().Local())),"00:00:00"),msgch:make(chan tea.Msg,1),tasks:[]Task{{title:"Refreshing item"},{title:"Validasi"},{title:"Checkout get"}}}
}
type countdownMsg int64
func countdownFormat(d time.Duration) string { return fmt.Sprintf("%02d:%02d:%02d",int(d.Hours()),int(d.Minutes())%60,int(d.Seconds())%60) }
func countdown(fsale time.Time) tea.Cmd { return func() tea.Msg { time.Sleep(time.Second-time.Since(time.Now().Round(time.Second))); return countdownMsg(fsale.Sub(time.Now().Local())) } }
func (m *TimerModel) Init() tea.Cmd { go m.checkout(); return tea.Batch(waitForMsg(m.msgch),m.countdownCmd) }
func (m *TimerModel) View() string {
  var b strings.Builder
  b.WriteString("Mulai pada "+blueStyle.Render(m.countdownView)+"\n")
  for _,task := range m.tasks {
    var cursor string; var style func(string) string
    switch task.status { case statusPending: cursor="[ ] "; style=blurredStyle.Render; case statusRunning: cursor="[*] "; style=blueStyle.Render; case statusDone: if task.err!=nil { cursor="[𐄂] "; style=errorStyle.Render } else { cursor="[✓] "; style=successStyle.Render } }
    b.WriteString(style(cursor+task.title)+"  "+blueStyle.Render(task.duration.Round(time.Millisecond).String())+"\n")
  }
  if m.err!=nil { b.WriteString("\n"+errorStyle.Copy().Width(m.win.Width-1).Render(m.err.Error())+"\n") } else if m.spent!=0 { b.WriteString("\nPersiapan checkout selesai dalam "+ternary(m.spent.Seconds()<2,successStyle,warnStyle).Render(m.spent.String())+"\n\nBelum ada pesanan yang dikirim. Periksa dan konfirmasi sendiri di Shopee.") }
  return b.String()+"\n"
}
type taskUpdateMsg struct { status TaskStatus }
type checkoutResultMsg struct { spent time.Duration }
func (m *TimerModel) checkout() {
  start:=time.Now(); m.msgch<-taskUpdateMsg{statusRunning}; updated:=m.item.Item
  if !m.item.Item.IsFlashSale() { wait:=time.Until(m.fsale)-*subFSTime; if wait>0 { time.Sleep(wait) }; start=time.Now(); var err error; updated,err=m.c.FetchItem(m.item.ShopID(),m.item.ItemID()); if err!=nil { m.msgch<-err; close(m.msgch); return } }
  m.msgch<-taskUpdateMsg{statusDone}; citem:=shopee.ChooseModel(updated,m.item.ChosenModel().ModelID())
  m.msgch<-taskUpdateMsg{statusRunning}; if err:=m.c.ValidateCheckout(citem); err!=nil { m.msgch<-err; close(m.msgch); return }; m.msgch<-taskUpdateMsg{statusDone}
  if *delay>0 { time.Sleep(*delay) }
  m.msgch<-taskUpdateMsg{statusRunning}; _,err:=m.c.CheckoutGetQuick(shopee.CheckoutParams{Addr:m.addr,Item:citem,Payment:m.payment,PaymentOption:m.paymentOption,Logistic:m.logistic}.WithTimestamp(time.Now().Unix()))
  if err!=nil { m.msgch<-err; close(m.msgch); return }; m.msgch<-taskUpdateMsg{statusDone}
  m.msgch<-checkoutResultMsg{spent:time.Since(start)}; close(m.msgch)
}
func waitForMsg(ch <-chan tea.Msg) tea.Cmd { return func() tea.Msg { return <-ch } }
func (m *TimerModel) Update(msg tea.Msg) (tea.Model,tea.Cmd) {
  switch msg:=msg.(type) {
  case countdownMsg: d:=time.Duration(msg); m.countdownView=countdownFormat(d); if d-*subFSTime<=0 { return m,nil }; return m,m.countdownCmd
  case checkoutResultMsg: m.spent=msg.spent; return m,tea.Quit
  case taskUpdateMsg: if m.currentTask>=len(m.tasks) { return m,nil }; m.tasks[m.currentTask].status=msg.status; if msg.status==statusDone { m.tasks[m.currentTask].duration=time.Since(m.currentTaskStart); m.currentTask++ } else if msg.status==statusRunning { m.currentTaskStart=time.Now() }; return m,waitForMsg(m.msgch)
  case error: m.err=msg; if m.currentTask<len(m.tasks) { m.tasks[m.currentTask].err=msg; m.tasks[m.currentTask].status=statusDone }; return m,tea.Quit
  case tea.WindowSizeMsg: m.win=msg
  }; return m,nil
}
