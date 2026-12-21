#include <esp_timer.h>
#include <time.h>
struct Traffic {
 unsigned long long down,up,rx,tx;
 int ping;
 char nic[13];
 uint32_t at;
 bool valid;
};
Traffic traffic[2]={},shown={};
int64_t epochDelta=0;
time_t clockSec=0;
bool networkScreen=false;
void nextView(){
 if(networkScreen){networkScreen=false;charts=false;}
 else if(charts){networkScreen=true;charts=false;}
 else charts=true;
}
bool acceptTraffic(int host,const String& v){
 Traffic t={};long long stamp;int end=0;
 if(sscanf(v.c_str(),"%lld,%llu,%llu,%llu,%llu,%d,%12[A-Za-z0-9._-]%n",&stamp,&t.down,&t.up,&t.rx,&t.tx,&t.ping,t.nic,&end)!=7||end!=v.length()||stamp<1600000000LL||stamp>4102444800LL)return false;
 Lock lock;
 t.at=millis();t.valid=true;traffic[host]=t;
 epochDelta=stamp-esp_timer_get_time()/1000000;
 return true;
}
void trafficView(uint16_t accent){
 const auto &t=shown;
 if(!t.valid||millis()-t.at>8000){
  textAt(10,58,"NETWORK OFFLINE",0xf986,16,false,220);return;
 }
 char buf[40];
 const char* labels[]={"DOWN","UP","RX","TX",t.nic};
 for(int i=0;i<5;i++){
  int y=24+i*22;
  if(i<2)snprintf(buf,sizeof buf,"%.2f Mb/s",(i?t.up:t.down)/125000.);
  else if(i<4)snprintf(buf,sizeof buf,"%llu pkt",i==2?t.rx:t.tx);
  else if(t.ping<0)strcpy(buf,"PING --");
  else snprintf(buf,sizeof buf,"PING %d ms",t.ping);
  textAt(5,y,labels[i],i==1?0x5755:accent,15,false,i==4?103:60);
  textAt(235,y,buf,0xffff,15,true,i==4?118:165);
 }
}
