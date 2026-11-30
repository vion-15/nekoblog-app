import { CircleAlert } from "lucide-react";
import { Card, CardContent, CardFooter, CardHeader } from "./ui/card";
import { Button } from "./ui/button";

type Props = {
    onCancel: () => void;
}

export default function DialogBoxConfirm({ onCancel }: Props) {

    function handleCancel() {
        history.pushState(null, "");
        onCancel();
    };

    function handleLeave() {
        window.history.back();
    }

    return (
        <div className="bg-black/60 absolute w-full h-screen top-0">
            <Card className="max-h-52 absolute top-1/2 left-1/2 -translate-x-1/2 -translate-y-1/2 w-2xs lg:w-xs">
                <CardHeader className="flex justify-center">
                    <CircleAlert className="w-full text-red-700 size-6 lg:size-8" />
                </CardHeader>
                <CardContent className="border-t py-3">
                    <p className="text-sm lg:text-base">Do you want to leave this page?</p>
                </CardContent>
                <CardFooter className="flex justify-end gap-2">
                    <Button onClick={handleCancel} className="text-[12px] lg:text-sm">Cancel</Button>
                    <Button onClick={handleLeave} className="text-[12px] lg:text-sm">Leave</Button>
                </CardFooter>
            </Card>
        </div>
    );
}