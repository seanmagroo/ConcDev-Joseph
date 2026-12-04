CC=g++
CFLAGS= -std=c++11 -pthread

ALL: helloThreads.exe mutualEx.exe

helloThreads.exe: helloThreads.cpp Semaphore.cpp Semaphore.h
	$(CC) $(CFLAGS) helloThreads.cpp Semaphore.cpp -o helloThreads.exe

mutualEx.exe: mutualEx.cpp Semaphore.cpp Semaphore.h
	$(CC) $(CFLAGS) mutualEx.cpp Semaphore.cpp -o mutualEx.exe

CLEAN:
	del /Q helloThreads.exe mutualEx.exe