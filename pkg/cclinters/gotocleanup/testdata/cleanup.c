int one_block(int a)
{
	char *p = get(a);

	if (!p)
		goto out;
	use(p);
out:
	free(p);
	return a;
}

int several_blocks(int a)
{
	if (a == 1)
		goto err;
	if (a == 2)
		goto fail;
	return 0;
fail:
	close(a);
	return -2;
err:
	free(b);
	goto out;
out:
	log_exit();
	return -1;
}

int early(int a)
{
	if (a)
		goto err_b;
	if (b)
		goto err_a;
	return 0;
err_b:
	if (a > 2)
		return 1; // want "return in the cleanup after 'err_b' skips the rest of it"
	free(b);
err_a:
	switch (a) {
	case 1:
		return 2; // want "after 'err_a'"
	case 2:
		free(c);
	}
	while (a--) {
		if (a == 7) {
			return 3; // want "after 'err_a'"
		}
		fclose(d[a]);
	}
	return -1;
}

int goes_on_to_another_cleanup(int a)
{
	if (a)
		goto err;
out:
	free(a);
	return 0;
err:
	if (a > 2)
		return 1;
	goto out; // want "goto jumps back to 'out'"
}

int goes_on_to_a_later_cleanup(int a)
{
	if (a == 1)
		goto err;
	if (a == 2)
		goto out;
	return 0;
err:
	if (a > 2)
		return 1; // want "after 'err'"
	goto out;
other:
	return 5;
out:
	return 0;
}

int nothing_is_skipped(int a)
{
	if (a)
		goto out;
out:
	free(a);
	if (a == 1)
		return 1;
	else
		free(b);
	if (a == 2)
		return finish(a);
	a = 3;
	return finish(a);
}

int the_block_of_another_label(int a)
{
	if (a == 1)
		goto one;
	goto two;
one:
	if (a > 2)
		return 1;
	return 2;
two:
	free(a);
	return 3;
}

int unreachable(int a)
{
	if (a)
		goto out;
	return 0;
out:
	return 1; // want "after 'out'"
	free(a);
	return 2;
}

void unreachable_end(int a)
{
	if (a)
		goto out;
	return;
out:
	free(a);
	return;
	free(b);
}

/* The label is in the middle of ordinary code. */
int no_cleanup(int a)
{
	if (a)
		goto check;
	prepare(a);
check:
	if (a == 2)
		return find_closest(a);
	move(a);
	closest(a);
	return 0;
}

int label_in_a_block(int a)
{
	if (a) {
		if (b)
			goto out;
		use(a);
out:
		if (c)
			return 1;
		free(a);
	}
	return 0;
}

int only_jumps_back(int a)
{
again:
	if (a == 1)
		return 1;
	free(a);
	if (a)
		goto again; // want "goto jumps back to 'again'"
	return 0;
}

int branches(int a)
{
	if (a)
		goto out;
#ifdef A
out:
	if (a == 2)
		return 2; // want "after 'out'"
	free(a);
#else
out:
	close(a);
#endif
	return 1;
}

int return_in_branch(int a)
{
	if (a)
		goto out;
	return 0;
out:
	use(a);
#ifdef A
	if (a == 3)
		return 3;
	return 1;
#elif defined(B)
	free(b);
	return 4;
#else
	if (a == 2)
		return 2; // want "after 'out'"
#endif
	free(a);
	return 2;
}

int back_in_branches(int a)
{
#ifdef A
again:
	use(a);
#endif
	if (a)
		goto again;
#ifndef A
again:
	use(b);
#endif
	return 0;
}

int both_branches_back(int a)
{
#ifdef A
again:
	use(a);
#else
again:
	use(b);
#endif
	if (a)
		goto again; // want "goto jumps back to 'again'"
	return 0;
}

int label_in_macro(int a)
{
	DECLARE_RETRY(again)
	if (a)
		goto again;
	return 0;
}

int old_style(a)
int a;
{
	if (a)
		goto out;
	return 0;
out:
	if (b)
		return 1; // want "after 'out'"
	free(a);
	return 2;
}

#define RETRY goto again

int computed(int a)
{
	static void *targets[] = { &&one, &&two };
one:
	use(a);
	goto *targets[a];
two:
	if (a)
		return 1;
	free(a);
	return 0;
}

int outer(int a)
{
	int inner(int b)
	{
		if (b)
			goto out;
		return 1;
	}

	if (a)
		goto out;
	return 0;
out:
	free(a);
	return 1;
}
