#pragma once
#include <stdint.h>
struct Recovery{
 uint32_t ok=0,miss=0,run=0,longest=0,good=0,kicks=0,last=0;
 uint32_t refresh=0,hard=0,lastHard=0;
 bool tried=false;
 void reset(){run=good=0;tried=false;}
 void probe(bool reply){
  if(reply){ok++;run=0;tried=false;if(good<3)good++;}
  else{miss++;run++;if(run>longest)longest=run;}
 }
 bool canCycle(uint32_t now)const{return !hard||now-lastHard>=600000;}
 void cycle(uint32_t now){hard++;lastHard=now;last=now;kicks++;reset();}
 unsigned act(uint32_t now,bool busy){
  if(busy||good<3||run<3)return 0;
  if(!tried){tried=true;refresh++;return 1;}
  if(run<10||(kicks&&now-last<90000u))return 0;
  if(kicks&&now-last<300000u&&canCycle(now)){cycle(now);return 3;}
  kicks++;last=now;reset();return 2;
 }
};
