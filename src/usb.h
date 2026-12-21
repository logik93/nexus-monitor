#pragma once
// Service on the selected COM port responds only to authenticated requests.
// A single outstanding nonce binds a reading to this board and expires on the next poll.
namespace cable {
char ticket[17]={};
const char digits[]="0123456789abcdef";
bool sign(const char* body,char* hex){
 uint8_t digest[32];
 if(!tag((const uint8_t*)body,strlen(body),digest))return false;
 for(int i=0;i<32;i++){hex[i*2]=digits[digest[i]>>4];hex[i*2+1]=digits[digest[i]&15];}
 hex[64]=0;return true;
}
void emit(char type){
 char msg[24],hex[65];snprintf(msg,sizeof msg,"NX5%c %s",type,ticket);
 if(sign(msg,hex))Serial.printf("%s %s\n",msg,hex);
}
bool parse(char* line,int* a){
 if(!ticket[0]||strncmp(line,"NX5! ",5)||strlen(line)<104||strncmp(line+5,ticket,16)||line[21]!=' ')return false;
 char* sig=strrchr(line,' ');if(sig<=line+22||strlen(sig+1)!=64)return false;
 *sig++=0;char hex[65];if(!sign(line,hex))return false;
 unsigned diff=0;for(int i=0;i<64;i++)diff|=hex[i]^sig[i];if(diff)return false;
 char* p=line+22;
 for(int i=0;i<9;i++){
  char* end;long v=strtol(p,&end,10);
  if(p==end||v< -1||v>4000000||*end!=(i==8?'\0':','))return false;
  a[i]=v;p=end+1;
 }
 for(int i=9;i<13;i++)a[i]=-1;
 return true;
}
void consume(char* line){
 int a[13];if(!parse(line,a))return;
 {
  Lock lock;uint32_t t=millis();
  if(seen[0])recordGap(t-seen[0]);
  publishReading(0,a,t);usbSeen=t;usbCount++;
  study.receive(t,false);if(study.phase>=0)study.stats[study.phase].usb++;
 }
 emit('+');ticket[0]=0;
}
void poll(){
 static char input[192];static size_t used=0;static uint32_t last=0,period=0;
 for(int n=0;n<200&&Serial.available();n++){
  int c=Serial.read();
  if(c=='\n'){
   if(used<sizeof input){input[used]=0;consume(input);}
   used=0;
  }else if(c!='\r'&&used<sizeof input){if(c<32||c>126)used=sizeof input;else input[used++]=c;}
 }
 uint32_t now=millis();if(now-last<period)return;
 last=now;{Lock lock;period=rate();}
 snprintf(ticket,sizeof ticket,"%08x%08x",esp_random(),esp_random());
 emit('?');
}
}
