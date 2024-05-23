	.text

	.globl itoa
	.type itoa, @function
itoa:
	pushl %ebp
	movl %esp, %ebp
	subl $4, %esp
	subl $4, %esp
	subl $4, %esp
	subl $4, %esp
	subl $4, %esp
	movl $61, %eax
	movl %eax, -12(%ebp)
	movl 8(%ebp), %eax
	movl %eax, -4(%ebp)
L1:
	movl -4(%ebp), %eax
	pushl %eax
	movl $0, %eax
	movl %eax, %ebx
	popl %eax
	cmp %ebx, %eax
	jle L3
L2:
	movl -4(%ebp), %eax
	pushl %eax
	movl $10, %eax
	pushl %eax
	call mod
	addl $8, %esp
	movl %eax, -8(%ebp)
	movl -8(%ebp), %eax
	pushl %eax
	movl $0, %eax
	movl %eax, %ebx
	popl %eax
	cmp %ebx, %eax
	jne L5
L4:
	movl $1, %eax
	movl %eax, -8(%ebp)
L5:
	movl -8(%ebp), %eax
	pushl %eax
	movl $48, %eax
	movl %eax, %ebx
	popl %eax
	add %ebx, %eax
	push %eax
	movl -12(%ebp), %eax
	lea heap+0, %edx
	add %eax, %edx
	pop %eax
	movb %al, (%edx)
	movl -12(%ebp), %eax
	pushl %eax
	movl $1, %eax
	movl %eax, %ebx
	popl %eax
	sub %ebx, %eax
	movl %eax, -12(%ebp)
	movl -4(%ebp), %eax
	pushl %eax
	movl $10, %eax
	movl %eax, %ebx
	popl %eax
	xor %edx, %edx
	idiv %ebx
	movl %eax, -4(%ebp)
	jmp L1
L3:
	movl $0, %eax
	push %eax
	movl $63, %eax
	lea heap+0, %edx
	add %eax, %edx
	pop %eax
	movb %al, (%edx)
	movl $10, %eax
	push %eax
	movl $62, %eax
	lea heap+0, %edx
	add %eax, %edx
	pop %eax
	movb %al, (%edx)
	lea heap+0, %eax
	pushl %eax
	movl -12(%ebp), %eax
	movl %eax, %ebx
	popl %eax
	add %ebx, %eax
	pushl %eax
	movl $1, %eax
	movl %eax, %ebx
	popl %eax
	add %ebx, %eax
	jmp L0
L0:
	movl %ebp, %esp
	popl %ebp
	ret

	.globl fib
	.type fib, @function
fib:
	pushl %ebp
	movl %esp, %ebp
	subl $4, %esp
	subl $4, %esp
	subl $4, %esp
	subl $4, %esp
	movl $0, %eax
	movl %eax, -4(%ebp)
	movl $1, %eax
	movl %eax, -8(%ebp)
	movl $0, %eax
	movl %eax, -12(%ebp)
L7:
	movl -12(%ebp), %eax
	pushl %eax
	movl 8(%ebp), %eax
	movl %eax, %ebx
	popl %eax
	cmp %ebx, %eax
	jge L9
L8:
	movl -8(%ebp), %eax
	pushl %eax
	movl -4(%ebp), %eax
	movl %eax, %ebx
	popl %eax
	add %ebx, %eax
	movl %eax, -16(%ebp)
	movl -8(%ebp), %eax
	movl %eax, -4(%ebp)
	movl -16(%ebp), %eax
	movl %eax, -8(%ebp)
	movl -12(%ebp), %eax
	pushl %eax
	movl $1, %eax
	movl %eax, %ebx
	popl %eax
	add %ebx, %eax
	movl %eax, -12(%ebp)
	jmp L7
L9:
	movl -4(%ebp), %eax
	jmp L6
L6:
	movl %ebp, %esp
	popl %ebp
	ret

	.globl main
	.type main, @function
main:
	pushl %ebp
	movl %esp, %ebp
	movl $10, %eax
	pushl %eax
	call fib
	addl $4, %esp
	pushl %eax
	call itoa
	addl $4, %esp
	pushl %eax
	call print
	addl $4, %esp
	movl $0, %eax
	jmp L10
L10:
	movl %ebp, %esp
	popl %ebp
	ret

	.data

	.bss
	heap: .space 8192, 0x0
