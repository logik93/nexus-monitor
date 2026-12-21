#pragma once
#include <stdint.h>
struct WebSwitch{
 enum Phase{Online,Pending,Off};
 Phase phase=Online;
 uint32_t since=0,duration=0;
 bool schedule(uint32_t now,unsigned minutes){
  if(phase!=Online||(minutes!=10&&minutes!=30&&minutes!=0))return false;
  since=now;duration=minutes*60000u;phase=Pending;return true;
 }
 bool due(uint32_t now) const{return phase==Pending&&now-since>=1200;}
 bool expired(uint32_t now) const{return phase==Off&&duration&&now-since>=duration;}
 void stopped(uint32_t now){phase=Off;since=now;}
 void resume(){phase=Online;}
};
