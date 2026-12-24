/// \brief We recieve. want "`recieve`"
/**< recieve*/ // want "`recieve`"
auto r = R"teh(teh text
 \nrecieve
 has no escapes recieve)teh"; // want "`recieve`" want:-2 "`teh`"
auto recieve = L"recieve"; // want "`recieve`"
//recieve want "`recieve`"
// the caf\xe9ther, éther and don't, ' - -recieve
