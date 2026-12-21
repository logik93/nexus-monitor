#include "../src/body.h"
#include <cassert>
#include <string>
struct Body:std::string{
 bool concat(const char*p,size_t n){assert(p[n]==0);append(p,n);return true;}
};
int main(){
 for(size_t length:{1,21,33,511,512,513,1024,1800}){
  Body b;
  while(b.size()<length)assert(appendBlock(b,length-b.size(),[](char*p,size_t n){memset(p,'x',n);return int(n);}));
  assert(b==std::string(length,'x'));
 }
 Body b;
 assert(!appendBlock(b,512,[](char*p,size_t){p[0]=0;return 1;}));
 assert(!appendBlock(b,512,[](char*,size_t){return -1;}));
}
