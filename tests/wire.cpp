// Host harness for interoperability with the Go client. No ESP32 radio required.
#include <cstdint>
#include <string>
#include <cstring>
#include <cassert>
#include <cstdio>
#include <unistd.h>
#include <sys/random.h>
#include <sys/socket.h>
#include <arpa/inet.h>
#include <signal.h>
using esp_err_t=int;
const int ESP_FAIL=-1,ESP_OK=0;
struct String:std::string {
 using std::string::string;
 bool reserve(unsigned int n){std::string::reserve(n);return true;}
 bool concat(const char*p,size_t n){append(p,n);return true;}
};
String ADMIN_PASS="example-pass-58",PUSH_KEY="example-key";
uint32_t millis(){return 0;}
void esp_fill_random(void*dst,size_t n){assert(getrandom(dst,n,0)==ssize_t(n));}
#include "../src/wire.h"
int main(){
 signal(SIGPIPE,SIG_IGN);assert(keys58());
 int s=socket(AF_INET,SOCK_STREAM,0);
 sockaddr_in a={};a.sin_family=AF_INET;a.sin_addr.s_addr=htonl(INADDR_LOOPBACK);
 assert(bind(s,(sockaddr*)&a,sizeof a)==0);assert(listen(s,4)==0);
 socklen_t sz=sizeof a;getsockname(s,(sockaddr*)&a,&sz);
 printf("%u\n",ntohs(a.sin_port));fflush(stdout);
 for(;;){
  int fd=accept(s,nullptr,nullptr);assert(fd>=0);
  Command r(fd);
  if(r.begin()){
   std::string data(r.size,0);size_t pos=0;
   while(pos<r.size){size_t n=std::min(size_t(1024),r.size-pos);if(!r.read(data.data()+pos,n))break;pos+=n;}
   if(pos==r.size){
    if(r.op==12)data.resize(42);
    if(r.op==1)data=std::string(32000,'N');
    r.extra="::::::::::::";r.interval=750;r.answer(200,data.data(),data.size());
   }
  }
  close(fd);
 }
}
