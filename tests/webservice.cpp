#include <cassert>
#include <string>
#include <cstdio>
#include <cstdint>
using String=std::string;
struct Lock{};
uint32_t t,linkLosses,accepted,usbCount,ackFail;
bool updating=false,trial=false,radioTrial=false;
struct {uint32_t ok,miss,kicks;} gwProbe;
uint32_t millis(){return t;}
int a=80,b=81,calls=0;int *api=&a,*stream=&b;
constexpr int ESP_OK=0;
int httpd_stop(int *h){assert(*h==80||*h==81);calls++;return 0;}
#include "../src/webtest.h"
int main(){
 assert(!serviceWeb()&&!webQuiet());
 assert(web.schedule(0,10));t=1199;assert(!serviceWeb());
 t++;updating=true;assert(!serviceWeb());updating=false;
 assert(serviceWeb()&&calls==2&&!api&&!stream);
 accepted=555;gwProbe.ok=234;linkLosses=2;gwProbe.miss=10;
 t+=599999;assert(serviceWeb());t++;
 assert(!serviceWeb()&&webReport&&lastWeb.seconds==600&&lastWeb.udp==555&&lastWeb.loss==2&&lastWeb.miss==10);
 assert(webResult().find("555")!=String::npos);
 api=&a;stream=&b;assert(web.schedule(t,0));t+=1200;
 assert(serviceWeb());t+=9000000;assert(serviceWeb());
 wakeWeb=true;assert(!serviceWeb()&&!webQuiet()&&lastWeb.seconds==9000&&lastWeb.udp==0);
}
