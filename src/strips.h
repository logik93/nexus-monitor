#pragma once
#include <stdint.h>
// Coalesce adjacent changed rows. A full refresh also repairs missed LCD writes.
template<class Hash,class Send>
int flushRows(uint16_t *image,uint32_t *hashes,bool force,Hash hash,Send send){
 int start=-1,rows=0;
 for(int y=0;y<=135;y++){
  bool dirty=false;
  if(y<135){
   uint32_t v=hash((const uint8_t*)(image+240*y),480);
   dirty=force||v!=hashes[y];hashes[y]=v;
  }
  if(dirty&&start<0)start=y;
  if(!dirty&&start>=0){
   rows+=y-start;send(start,y-start,image+240*start);start=-1;
  }
 }
 return rows;
}
