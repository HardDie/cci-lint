/* Sends the the packet to
 * to the server. */
int packets;
const char *greeting = "Grüße";

int send(int count, int соunt)
{
	char buffer[1500];

	buffer[0] = 'a';

	if (count > 20) {
		return send(80, соunt);
	}

	return buffer[0] * 7;
}
