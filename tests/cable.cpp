#include<bits/stdc++.h>
#include<openssl/hmac.h>
using namespace std;
struct Lock{};
uint32_t t,seen[3],usbSeen,usbCount;
uint32_t millis(){return t;}
int rate(){return 500;}
int dataSet[3][13];
void recordGap(uint32_t x){assert(x==500);}
uint32_t esp_random(){return rand();}
struct {int phase=0;void receive(uint32_t,bool){}struct{int usb=0;}stats[1];}study;
struct {string buffer;int available(){return buffer.size();}int read(){int c=buffer.front();buffer.erase(0,1);return c;}
 template<class... Ts>void printf(const char* fmt,Ts... a){::printf(fmt,a...);fflush(stdout);}
}Serial;
bool tag(const uint8_t* src,size_t len,uint8_t* mac){return HMAC(EVP_sha256(),"demo",4,src,len,mac,nullptr);}
void publishReading(int i,const int*a,uint32_t t){memcpy(dataSet[i],a,sizeof dataSet[i]);seen[i]=t;}
#include "../src/usb.h"
int main(){
 for(int i=1;i<=1000;i++){
   t+=500;cable::poll();string line;if(!getline(cin,line))return 2;
   Serial.buffer=line+"\n";cable::poll();
   assert(usbCount==i&&study.stats[0].usb==i&&dataSet[0][0]==i%100&&dataSet[0][2]==-1&&dataSet[0][8]==32768);
   Serial.buffer=line+"\n";cable::poll();assert(usbCount==i);
 }
}
