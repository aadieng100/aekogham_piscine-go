cd the-final-cl-test/mystery/
var1=$(head -n 179 streets/Buckingham_Place | tail -n 1 | cut -d "#" -f2)
echo $var1
cat interviews/interview-$var1
 echo $MAIN_SUSPECT