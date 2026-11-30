import "server-only"
import { cookies } from "next/headers";

export default async function getTheme() {
    const cookieStore = await cookies();
    const theme = cookieStore.get("theme")?.value;
    return theme
}