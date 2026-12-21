#pragma once
// Only netWatch writes this ring. Each record is one atomic NVS key.
struct NetEvent{uint32_t id,sec,kind,reason;};
NetEvent records[10]={};
uint32_t logHead=0,logErrors=0;
Preferences journal;
bool journalOK=false;
void openJournal(){
 journalOK=journal.begin("netlog56",false);
 if(!journalOK){logErrors++;return;}
 for(unsigned i=0;i<10;i++){
  char key[]={'e',char('0'+i),0};
  if(journal.isKey(key)&&journal.getBytesLength(key)==sizeof(NetEvent)){
   NetEvent e={};if(journal.getBytes(key,&e,sizeof e)==sizeof e&&e.id%10==i){
    records[i]=e;logHead=max(logHead,e.id);
   }
  }
 }
}
void logFault(uint32_t kind,uint32_t code){
 static uint32_t prev[7]={};
 uint32_t now=millis();
 if(kind>6||(prev[kind]&&now-prev[kind]<60000))return;
 prev[kind]=now;
 NetEvent e={logHead+1,now/1000,kind,code};
 char key[]={'e',char('0'+e.id%10),0};
 bool saved=journalOK&&journal.putBytes(key,&e,sizeof e)==sizeof e;
 Lock l;if(!saved)logErrors++;logHead=e.id;records[e.id%10]=e;
}
String faultList(){
 const char *names[]={"---","ARP","Ponowne łączenie","Restart radia","Utrata Wi-Fi","Uwierzytelnianie","Błąd połączenia"};
 NetEvent copy[10];uint32_t head;
 {Lock l;memcpy(copy,records,sizeof copy);head=logHead;}
 String s="Historia sieci • sekundy od startu danej sesji\n";
 for(unsigned i=0;i<10&&i<head;i++){
  auto e=copy[(head-i)%10];
  if(e.id==head-i&&e.kind<7)s+="#"+String(e.id)+"   "+String(e.sec)+" s   "+names[e.kind]+"   "+String(e.reason)+"\n";
 }
 if(!head)s+="Brak zdarzeń";
 return s;
}
