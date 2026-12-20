#pragma once
#include <stdint.h>
#include <stddef.h>
// Pixels are stored as bytes in LCD order. Each run is count/RGB565-hi/RGB565-lo.
template<class Sink>
bool encodeRuns(const uint16_t *pixels,size_t count,Sink emit){
 for(size_t start=0;start<count;){
  size_t end=start+1;
  while(end<count && end-start<255 && pixels[end]==pixels[start])++end;
  if(!emit(uint8_t(end-start),pixels[start]))return false;
  start=end;
 }
 return true;
}
