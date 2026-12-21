#!/bin/bash
set -eu
cd "$(dirname "$0")"/..
target=$(mktemp)
trap 'rm -f "$target"' EXIT
{
cat <<'CPP'
#include <atomic>
#include <string>
#include <cassert>
#include <cerrno>
#include <cstdint>
#include <sys/socket.h>
using String=std::string;
int limit,actual=38,errors[3],calls,waited;
#define ESP_OK 0
int esp_wifi_set_max_tx_power(int8_t p){limit=p;return 0;}
int esp_wifi_get_max_tx_power(int8_t* p){*p=actual;return 0;}
void delay(int ms){waited+=ms;}
int fakeSend(int,const void*,size_t len,int,sockaddr*,socklen_t){
 assert(calls<3);errno=errors[calls++];return errno?-1:int(len);
}
#define sendto fakeSend
CPP
sed -n '/^String profile=/,/^volatile bool radioTrial=/p; /^bool validRadio(/p' src/radio.h
cat <<'CPP'
int main(){
 assert(profile=="091"&&validRadio(profile)&&!validRadio("0:1"));
 applyPower();assert(limit==40&&txLimit==38&&!powerErrors);
 actual=78;applyPower();assert(powerErrors==1);
 actual=38;applyPower();assert(txLimit==38);
 auto reply=[](){calls=waited=0;return sendReply(0,nullptr,48,nullptr,0);};
 assert(reply()&&calls==1);
 errors[0]=ENOMEM;errors[1]=EAGAIN;
 assert(reply()&&calls==3&&waited==8&&txMem==1&&txAgain==1&&txRetryOK==1);
 errors[1]=errors[2]=ENOMEM;
 assert(!reply()&&calls==3&&waited==8&&txMem==4);
 errors[0]=EINVAL;assert(!reply()&&calls==1&&txOther==1);
}
CPP
} | g++ -std=c++17 -x c++ - -o "$target"
"$target"
