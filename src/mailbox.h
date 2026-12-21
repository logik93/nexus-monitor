#pragma once
// Each host has a single pending reading. Old samples never queue behind LCD writes.
struct Reading{int value[13];uint32_t at;};
QueueHandle_t inbox[3];
Reading screen[3]={};
void publishReading(int id,const int* a,uint32_t now){
 Reading r;memcpy(r.value,a,sizeof r.value);r.at=now;
 memcpy(dataSet[id],a,sizeof r.value);seen[id]=now;
 xQueueOverwrite(inbox[id],&r);
}
bool screenLive(int id){return screen[id].at&&millis()-screen[id].at<12000;}
SemaphoreHandle_t picture;
struct PictureLock{
 PictureLock(){xSemaphoreTake(picture,portMAX_DELAY);}
 ~PictureLock(){xSemaphoreGive(picture);}
};
uint8_t pictureHeader[23]={};
bool screenUSB=false;
