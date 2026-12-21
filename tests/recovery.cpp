#include "../src/recovery.h"
#include <cassert>
int main(){
 Recovery p;
 for(int i=0;i<100;i++){p.probe(false);assert(!p.act(i*2000,false));}
 for(int i=0;i<3;i++)p.probe(true);
 for(int i=0;i<10;i++){
  p.probe(false);assert(!p.act(210000,true));
  if(i<9)assert(p.act(211000,false)==(i==2?1:0));
 }
 assert(p.act(220000,false)==2);
 for(int i=0;i<100;i++)p.probe(false);
 assert(!p.act(420000,false));
 for(int i=0;i<3;i++)p.probe(true);
 for(int i=0;i<10;i++)p.probe(false);
 assert(p.act(270000,false)==1);
 assert(!p.act(270000,false));
 assert(p.act(320000,false)==3);
 assert(!p.canCycle(500000)&&p.canCycle(920000));
 p.cycle(0xffffff00u);assert(!p.canCycle(500)&&p.canCycle(700000));
}
