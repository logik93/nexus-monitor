#include <cassert>
#include <cstdint>
#include <cstring>
#include <algorithm>
#include <string>
using std::max;
struct String:std::string{
 using std::string::string;
 String(std::string s):std::string(s){}
 String(uint32_t n):std::string(std::to_string(n)){}
};
struct Lock{};
uint32_t t=10;
uint32_t millis(){return t;}
struct Preferences{
 unsigned char data[10][16]{};
 bool begin(const char*,bool){return true;}
 bool isKey(const char*k){return data[k[1]-48][0]!=0;}
 size_t getBytesLength(const char*){return 16;}
 size_t getBytes(const char*k,void*out,size_t n){assert(n==16);memcpy(out,data[k[1]-48],n);return n;}
 size_t putBytes(const char*k,void*in,size_t n){assert(n==16);memcpy(data[k[1]-48],in,n);return n;}
};
#include "../src/netlog.h"
int main(){
 openJournal();
 for(int i=1;i<=13;i++){logFault(1,i);logFault(1,i);t+=60001;}
 assert(logHead==13);
 memset(records,0,sizeof(records));logHead=0;openJournal();
 assert(logHead==13&&records[3].reason==13&&records[4].reason==4);
 auto s=faultList();
 assert(s.find("#13 ")<s.find("#4 ")&&s.find("#3 ")==String::npos);
}
