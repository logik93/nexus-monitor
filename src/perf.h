#pragma once
#include <esp_freertos_hooks.h>
static TaskHandle_t idleTask[2];
static volatile uint32_t ticks[2],idleTicks[2];
static int busyPct[2]={-1,-1};
static void IRAM_ATTR countTick(){
 int i=xPortGetCoreID();
 if(xTaskGetCurrentTaskHandle()==idleTask[i])idleTicks[i]++;
 ticks[i]++;
}
static void initMeter(){
 for(int i=0;i<2;i++){
  idleTask[i]=xTaskGetIdleTaskHandleForCPU(i);
  if(idleTask[i])esp_register_freertos_tick_hook_for_cpu(countTick,i);
 }
}
static void updateMeter(){
 static uint32_t last,old[2],rest[2];
 uint32_t now=millis();if(now-last<2000)return;last=now;
 for(int i=0;i<2;i++){
  uint32_t t=ticks[i],r=idleTicks[i],n=t-old[i],freeTicks=r-rest[i];
  old[i]=t;rest[i]=r;
  busyPct[i]=n?int(100-(uint64_t(min(n,freeTicks))*100+n/2)/n):-1;
 }
}
