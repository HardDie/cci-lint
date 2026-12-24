void kinds(void)
{
	for (;;)
		while (a)
			do // want "^function 'kinds' has control statements nested 5 deep, max is 2$"
				switch (a) {
				case 1:
					if (b)
						x();
				}
			while (b);
}

/* One report per function, where the limit is first crossed. */
void once(void)
{
	if (a) {
		if (b) {
			if (c) // want "'once' has control statements nested 4 deep"
				x();
		}
	}
	if (a)
		if (b)
			if (c)
				if (d)
					x();
}

void else_if(void)
{
	if (a)
		x();
	else if (b)
		y();
	else if (c)
		z();
	else if (d) {
		if (e)
			x();
	} else {
		if (e)
			x();
	}
}

void else_block(void)
{
	if (a) {
		x();
	} else {
		if (b)
			x();
		else {
			if (c) // want "nested 3 deep"
				x();
		}
	}
}

void blocks(void)
{
	{ { { if (a) { { if (b) x(); } } } } }
#if A
#if B
	if (a) x();
#endif
#endif
}

void broken(void)
{
	if (a) if (b) if (c) { int = ; }
}
