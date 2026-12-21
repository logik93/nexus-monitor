#include <initializer_list>
#include "../src/webswitch.h"
#include <cassert>
int main(){
 WebSwitch w;assert(!w.schedule(0,8));
 for(auto m : {10u,30u,0u}){
  uint32_t t=0xffffff00;
  assert(w.schedule(t,m));assert(!w.schedule(t,10));
  assert(!w.due(t+1199)&&w.due(t+1200));
  t+=1500;w.stopped(t);
  assert(!w.due(t+4000)&&!w.schedule(t,10));
  if(m)assert(!w.expired(t+m*60000-1)&&w.expired(t+m*60000));
  else assert(!w.expired(t+4000000000U));
  w.resume();assert(!w.expired(t+2000000));
 }
}
