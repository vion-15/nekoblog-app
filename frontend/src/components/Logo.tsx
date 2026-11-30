
import getTheme from "@/lib/theme";
import Image from "next/image";

export default async function Logo() {
    const theme = await getTheme();

    return (
        <Image
            src={theme == "default" ? "/logo.png" : "/logolight.png"}
            alt="gambar logo"
            width={125}
            height={125}
            className="md:w-16 md:h-16 lg:w-20 lg:h-20"
        />
    )
}