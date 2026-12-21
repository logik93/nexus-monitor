#include<bits/stdc++.h>
using namespace std;
struct String:string{
 using string::string;
 String(string v):string(v){}
 template<class T, enable_if_t<is_integral_v<T>,int> =0>String(T n):string(to_string(n)){}
};
uint32_t tm5=0,lastPage=0,linkLosses=0;uint32_t millis(){return tm5;}
int page=1;bool charts=true;
struct{bool sleep=false;bool setSleep(bool s){sleep=s;return true;}}WiFi;
#include "../src/study.h"
int main(){
 assert(study.report()=="idle");
 for(uint32_t start:{0u,UINT32_MAX-200000u}){
  tm5=start; study.begin(tm5);
  for(int i=0;i<5;i++){
   assert(page==0 && charts==(i==1) && WiFi.sleep==(i==3));
   for(int j=0;j<180;j++){
    if(i!=2 && !(i==4 && j>=20 && j<30))study.receive(tm5,true);
    if(i==1&&j==5)linkLosses++;
    tm5+=500; assert(study.advance(tm5)==(j==179));
   }
  }
  assert(study.stats[0].gap==500&&study.stats[1].losses==1&&study.stats[2].gap==90000&&study.stats[4].gap==5500);
  assert(page==1&&charts&&!WiFi.sleep);cout<<study.report()<<endl;
 }
 study.begin(tm5);
 for(int i=0;i<3;i++){tm5+=90000;study.advance(tm5);}
 study.finish(tm5,true);assert(!WiFi.sleep&&page==1&&charts&&study.aborted);
 study.begin(tm5,true);for(int i=0;i<960;i++){assert(!charts&&page==0&&!WiFi.sleep);study.receive(tm5,true);tm5+=500;assert(study.advance(tm5)==(i==959));}
 assert(study.stats[0].samples==960&&study.phase==-1&&charts&&page==1);cout<<study.report()<<endl;
}
