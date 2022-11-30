#!/bin/bash
cd the-final-cl-test/mystery/
export NUMERO_INTERVIEW=$(head -n 179 streets/Buckingham_Place | tail -n 1 | cut -d '#' -f2)
echo $NUMERO_INTERVIEW;
cat interviews/interview-$NUMERO_INTERVIEW
echo $MAIN_SUSPECT;
