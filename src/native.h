#pragma once
// No HTTP server, browser login, web polling or DNS dependency.
void nativeWorker(void*){
 if(!keys58()){Serial.println("Control key setup failed");vTaskDelete(nullptr);return;}
 vTaskPrioritySet(nullptr,2);
 int listener=-1;uint32_t epoch=0;
 for(;;){
  if(WiFi.status()!=WL_CONNECTED||epoch!=linkLosses){
   if(listener>=0)close(listener);
   listener=-1;ready58=false;epoch=linkLosses;
   delay(200);continue;
  }
  if(listener<0){
   listener=socket(AF_INET,SOCK_STREAM,IPPROTO_TCP);
   sockaddr_in a={};a.sin_family=AF_INET;a.sin_port=htons(49754);int on=1;
   if(listener>=0)setsockopt(listener,SOL_SOCKET,SO_REUSEADDR,&on,sizeof on);
   if(listener<0||bind(listener,(sockaddr*)&a,sizeof a)||listen(listener,4)||fcntl(listener,F_SETFL,O_NONBLOCK)<0){
    if(listener>=0)close(listener);
    listener=-1;delay(800);continue;
   }
   ready58=true;
  }
  int fd=accept(listener,nullptr,nullptr);
  if(fd<0){if(errno!=EAGAIN&&errno!=EWOULDBLOCK&&errno!=EINTR){close(listener);listener=-1;ready58=false;}delay(10);continue;}
  fcntl(fd,F_SETFL,0);
  timeval wait={2,0};int on=1;
  setsockopt(fd,SOL_SOCKET,SO_RCVTIMEO,&wait,sizeof wait);
  setsockopt(fd,SOL_SOCKET,SO_SNDTIMEO,&wait,sizeof wait);
  setsockopt(fd,IPPROTO_TCP,TCP_NODELAY,&on,sizeof on);
  Command cmd(fd);
  if(cmd.begin()){
   {Lock l;networkInput();}
   calls58++;if(nativeRoute(&cmd)!=ESP_OK)failed58++;
  }else{failed58++;delay(50);}
  close(fd);delay(1);
 }
}
