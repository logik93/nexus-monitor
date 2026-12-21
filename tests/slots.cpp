#include <cassert>
#include <string>
struct String:std::string {
 using std::string::string;
 String(std::string v):std::string(v){}
 String substring(int i,int j)const{return substr(i,j-i);}
};
bool validBase(const String& v){return v.length()==21;}
#include "../src/slots.h"
int main(){
 String s="013400134102030311190::::::::::::";
 int ids[8];
 assert(validLayout(s));
 for(int h=0;h<2;h++){
  for(int mode=0;mode<2;mode++){
   int limit=mode?2:4;
   assert(enabledSlots(s,h,mode,ids)==limit);
   for(int mask=0;mask<(1<<(limit*2));mask++){
    String v=s;
    int n=0,expected[8];
    for(int i=0;i<limit*2;i++){
     int pos=i<limit?(mode?12+h*2:5*h)+i:21+h*6+(mode?4:0)+i-limit;
     v[pos]=mask&(1<<i)?'0'+i:':';
     if(v[pos]!=':')expected[n++]=i;
    }
    assert(validLayout(v)==(n!=0));
    assert(enabledSlots(v,h,mode,ids)==n);
    for(int i=0;i<n;i++)assert(ids[i]==expected[i]);
   }
  }
 }
 s[21]='8';assert(!validLayout(s));
}
