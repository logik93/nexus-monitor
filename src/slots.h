#pragma once
// Keep the first 21 bytes for the legacy preview. Each host adds four bars and two charts.
int enabledSlots(const String& layout,int host,bool graphs,int* ids){
 int n=0,limit=graphs?2:4;
 for(int i=0;i<limit*2;i++){
  int pos=i<limit?(graphs?12+2*host:5*host)+i:21+6*host+(graphs?4:0)+i-limit;
  if(layout[pos]!=':')ids[n++]=layout[pos]-'0';
 }
 return n;
}
bool validLayout(const String& layout){
 if(layout.length()!=33||!validBase(layout.substring(0,21)))return false;
 for(int i=21;i<33;i++){
  char c=layout[i];if(c<'0'||c>':'||(i<27&&(c=='8'||c=='9')))return false;
 }
 int ids[8];
 for(int h=0;h<2;h++)if(!enabledSlots(layout,h,false,ids)||!enabledSlots(layout,h,true,ids))return false;
 return true;
}
