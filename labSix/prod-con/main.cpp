#include "SafeBuffer.h"
#include "Event.h"
#include <iostream>
#include <thread>
#include <vector>
#include <memory>


static const int num_threads = 100;
const int size=20;


/*! \fn producer
    \brief Creates events and adds them to buffer
*/

void producer(std::shared_ptr<SafeBuffer<std::shared_ptr<Event>>> theBuffer, int numLoops){

  for(int i=0;i<numLoops;++i){
    //Produce event and add to buffer
    std::shared_ptr<Event> e= std::make_shared<Event>(i);
    theBuffer->put(e);
  }


}

/*! \fn consumer
    \brief Takes events from buffer and consumes them
*/

void consumer(std::shared_ptr<SafeBuffer<std::shared_ptr<Event>>> theBuffer, int numLoops){

  for(int i=0;i<numLoops;++i){
    //Produce event and add to buffer
    std::shared_ptr<Event> e= theBuffer->get();
    e->consume();
  }


}

int main(void){

  std::vector<std::thread> vt(num_threads);
  std::shared_ptr<SafeBuffer<std::shared_ptr<Event>>> aBuffer( new SafeBuffer<std::shared_ptr<Event>>(size));
  /**< Launch the threads  */
  int i=0;
  for(std::thread& t: vt){
    if(i%2==0){
      t=std::thread(producer,aBuffer,10);
    }else{
      t=std::thread(consumer,aBuffer,10);
    }
    i++;
  }
  /**< Join the threads with the main thread */
  for (auto& v :vt){
      v.join();
  }
  return 0;
}