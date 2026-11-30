import Logo from "@/components/Logo";
import SignupForm from "@/components/SignupForm";

export default function Signup() {

    return (
        <>
            <div className="m-4 min-h-fit flex md:gap-2 md:mx-10 lg:mx-16 lg:gap-8 xl:min-h-[80vh] justify-center items-center">
                <div className="hidden md:flex md:flex-col md:items-center md:justify-center md:gap-1">
                    <Logo />
                    <p className="text-base font-bold lg:text-lg">Connect, Share and Discover</p>
                    <p className="text-chart-3 text-sm text-center lg:text-base">A place to share your thoughts, connect with others, and
                        discover something new every day.</p>
                </div>
                <SignupForm />
            </div>
        </>
    );
}