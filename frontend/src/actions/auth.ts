
type SignupSchemaData = {
    email: string,
    password: string,
}

export async function signup(formData: SignupSchemaData) {

    const res = await fetch(`${process.env.NEXT_PUBLIC_API_URL}/api/auth/signup`, {
        method: "POST",
        headers: {
            "Content-Type": "application/json",
            "Accept": "application/json",
        },
        body: JSON.stringify(formData),
        signal: AbortSignal.timeout(10000),
    });

    if (!res.ok) {
        throw new Error("Signup Failed");
    };

    console.log("Data berhasil dikirim");
}